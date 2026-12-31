package factory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"time"
)

// Tracker はチケットの状態（担当者・ステータス・ラベル）を読み書きする口。
// このサンプルはフォルダの JSON（FileTracker）だけ。Jira につなぐときは、この2つを Jira の API で作る。
type Tracker interface {
	Get(id string, initial TicketState) (TicketState, error)
	// Update は「今が from のときだけ to にする」。ほかの人が先に変えていたら ErrConflict。取り合いを防ぐ
	Update(id string, from, to TicketState) error
}

// ErrConflict は、読んだ後にほかの人が状態を変えていたとき。
var ErrConflict = errors.New("ほかの人が先にこのチケットの状態を変えました")

// FileTracker は dir/<ID>.json に状態を置く。初めて読むときはチケットの先頭の設定（initial）を使う。
// 書くときは <ID>.lock を「ないときだけ作る」で取ってから比べて書くので、同時に動いても片方だけが勝つ。
type FileTracker struct{ Dir string }

func (f FileTracker) path(id string) string { return filepath.Join(f.Dir, id+".json") }

// Get は今の状態。
func (f FileTracker) Get(id string, initial TicketState) (TicketState, error) {
	b, err := os.ReadFile(f.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return initial, nil
	}
	if err != nil {
		return TicketState{}, err
	}
	var s TicketState
	if err := json.Unmarshal(b, &s); err != nil {
		return TicketState{}, fmt.Errorf("%s を読めません: %w", f.path(id), err)
	}
	return s, nil
}

// Update は比べてから書く。
func (f FileTracker) Update(id string, from, to TicketState) error {
	if err := os.MkdirAll(f.Dir, 0o755); err != nil {
		return err
	}
	lock := filepath.Join(f.Dir, id+".lock")
	var lf *os.File
	var err error
	for i := 0; i < 50; i++ { // 他の人の書き込みが終わるのを最大5秒待つ
		lf, err = os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			break
		}
		// Windows では、ほかの人が消している途中のロックを作ろうとすると「Access is denied」になる（Windows の CI で見つかった）。
		// それも「使用中」として待つ
		if !errors.Is(err, os.ErrExist) && !(runtime.GOOS == "windows" && errors.Is(err, os.ErrPermission)) {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return fmt.Errorf("%s を取れません（ほかの人が書き込み中か、前の実行が残したまま）: %w", lock, err)
	}
	_ = lf.Close()
	defer os.Remove(lock)
	cur, err := f.Get(id, from)
	if err != nil {
		return err
	}
	if !sameState(cur, from) {
		return ErrConflict
	}
	b, _ := json.MarshalIndent(to, "", "  ")
	tmp := f.path(id) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	// Windows では、ほかの人が読んでいる最中のファイルは置き換えられないことがあるので、少し待ってやり直す
	for i := 0; ; i++ {
		err := os.Rename(tmp, f.path(id))
		if err == nil || runtime.GOOS != "windows" || !errors.Is(err, os.ErrPermission) || i >= 50 {
			return err
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func sameState(a, b TicketState) bool {
	norm := func(s TicketState) TicketState {
		if len(s.Labels) == 0 {
			s.Labels = nil
		}
		return s
	}
	return reflect.DeepEqual(norm(a), norm(b))
}
