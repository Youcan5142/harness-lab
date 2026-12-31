package factory

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// HandoffRequest は、外にいる作業者（人や、別に動いているAIのセッション）へ渡す1回分の作業。
type HandoffRequest struct {
	Ticket   string `json:"ticket"`
	Attempt  int    `json:"attempt"`
	Worktree string `json:"worktree"` // ここだけを書き換えてもらう
	Prompt   string `json:"prompt"`   // ファクトリーが作った指示（これだけを見て作業してもらう）
	Done     string `json:"done"`     // 終わったらこのファイルを置く。中身に一言書くとエビデンスに残る
	GiveUp   string `json:"giveUp"`   // あきらめるときはこのファイルを置く
	Since    string `json:"since"`
	Role     string `json:"role"`             // worker（ワーカー）か manager（マネージャー）
	Input    string `json:"input,omitempty"`  // マネージャー：読む JSON（チケット・日報・決まった手順の案）
	Output   string `json:"output,omitempty"` // マネージャー：書く JSON（{"splits":[…],"notes":"…"}）
}

// HandoffDir は依頼を置く場所（リポジトリの .factory/handoff）。
func HandoffDir(repo string) string { return filepath.Join(repo, ".factory", "handoff") }

// HandoffAgent は「コーディングエージェントの代わりに、外の作業者を待つ」コーディングエージェント。
// ファクトリーは今までどおり worktree を作り、指示を書き、終わったらチェック・検証・エビデンスを回す。
// その間の「書く」だけを、外の作業者に任せる。作業者は request.json の prompt だけを読み、worktree だけを書き換える。
func HandoffAgent(poll time.Duration) int {
	repo, ticket := os.Getenv("FACTORY_REPO_ROOT"), os.Getenv("FACTORY_TICKET")
	attempt, _ := strconv.Atoi(os.Getenv("FACTORY_ATTEMPT"))
	role := "worker"
	if os.Getenv("FACTORY_ROLE") == "manager" {
		// マネージャーは1回だけ。チケットの代わりに「manager」、回数は1として待つ
		role, ticket, attempt = "manager", "manager", 1
	}
	wt, err := os.Getwd()
	if err != nil || repo == "" || ticket == "" || attempt < 1 {
		fmt.Fprintln(os.Stderr, "handoff-agent: ファクトリーから呼ばれていません（FACTORY_REPO_ROOT・FACTORY_TICKET・FACTORY_ATTEMPT が要ります）")
		return 1
	}
	dir := HandoffDir(repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	key := fmt.Sprintf("%s-attempt%d", ticket, attempt)
	req := HandoffRequest{Ticket: ticket, Attempt: attempt, Worktree: wt, Prompt: os.Getenv("FACTORY_PROMPT_FILE"),
		Done: filepath.Join(dir, key+".done"), GiveUp: filepath.Join(dir, key+".giveup"), Since: time.Now().Format(time.RFC3339), Role: role}
	if role == "manager" {
		req.Prompt = ""
		req.Input, req.Output = os.Getenv("FACTORY_MANAGER_INPUT"), os.Getenv("FACTORY_MANAGER_OUTPUT")
	}
	_ = os.Remove(req.Done)
	_ = os.Remove(req.GiveUp)
	if err := writeJSON(filepath.Join(dir, "request.json"), req); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Printf("handoff-agent: %s（%s）の %d 回目を外の作業者に渡しました（%s）\n", ticket, role, attempt, filepath.Join(dir, "request.json"))
	start := time.Now()
	for {
		if b, err := os.ReadFile(req.Done); err == nil {
			_ = os.Remove(filepath.Join(dir, "request.json"))
			fmt.Printf("handoff-agent: 作業者が終わりました（%s）\n", time.Since(start).Round(time.Second))
			if note := strings.TrimSpace(string(b)); note != "" {
				fmt.Printf("handoff-agent: 作業者のひとこと: %s\n", note)
			}
			return 0
		}
		if b, err := os.ReadFile(req.GiveUp); err == nil {
			_ = os.Remove(filepath.Join(dir, "request.json"))
			if stop := os.Getenv("FACTORY_STOP_FILE"); stop != "" && role == "worker" {
				// あきらめた理由をファクトリーの「止まる合図」に渡す（ファクトリーは次の試行に進まず、人に聞く）
				_ = os.WriteFile(stop, b, 0o644)
			}
			fmt.Printf("handoff-agent: 作業者があきらめました: %s\n", strings.TrimSpace(string(b)))
			return 1
		}
		time.Sleep(poll)
	}
}

// LoadHandoff は今の依頼を読む（作業者が使う）。依頼がなければエラー。
func LoadHandoff(repo string) (*HandoffRequest, error) {
	b, err := os.ReadFile(filepath.Join(HandoffDir(repo), "request.json"))
	if err != nil {
		return nil, fmt.Errorf("今は依頼がありません（%s）", filepath.Join(HandoffDir(repo), "request.json"))
	}
	var r HandoffRequest
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("依頼が読めません: %w", err)
	}
	return &r, nil
}
