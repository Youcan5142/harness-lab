package factory

import (
	"encoding/json"
	"fmt"
	"strings"
)

// FromJira は Jira の課題の JSON（REST API の issue の形：key と fields）を、ファクトリーのチケットの形にする。
// 実際の Jira にはつながない。Webhook や検索の結果を保存したファイルを渡す想定。
// 受け入れテストの置き場所・言語・リスクは Jira の標準の項目にないので、team.jiraFields でカスタム項目を指す。
func FromJira(data []byte, team TeamConfig) (TicketInput, bool, error) {
	var raw struct {
		Key    string                     `json:"key"`
		Fields map[string]json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(data, &raw); err != nil || raw.Key == "" || raw.Fields == nil {
		return TicketInput{}, false, nil //nolint:nilerr // 読めないものは「Jira の形ではない」と答える（呼ぶ側がほかの形を試す）
	}
	str := func(name string) string { return jiraText(raw.Fields[name]) }
	in := TicketInput{ID: raw.Key, Title: str("summary"), Body: str("description"), Source: "jira",
		Priority: jiraName(raw.Fields["priority"]), Status: jiraName(raw.Fields["status"])}
	_ = json.Unmarshal(raw.Fields["labels"], &in.Labels)
	in.Assignee = jiraAssignee(raw.Fields["assignee"], team)
	for key, dst := range map[string]*string{"acceptanceDir": &in.AcceptanceDir, "lang": &in.Lang, "risk": &in.Risk} {
		if f := team.JiraFields[key]; f != "" {
			*dst = strings.TrimSpace(jiraText(raw.Fields[f]))
		}
	}
	if in.Title == "" {
		return in, true, fmt.Errorf("%s: summary（要約）がありません", in.ID)
	}
	return in, true, nil
}

// jiraAssignee は担当者を、team.members の trackerIds と合う名前にする。合わなければ表示名のまま。
func jiraAssignee(b json.RawMessage, team TeamConfig) string {
	var a struct {
		AccountID   string `json:"accountId"`
		Email       string `json:"emailAddress"`
		DisplayName string `json:"displayName"`
	}
	if json.Unmarshal(b, &a) != nil {
		return ""
	}
	for name := range team.Members {
		for _, id := range []string{a.AccountID, a.Email, a.DisplayName} {
			if id != "" && team.MemberMatches(id, name) {
				return name
			}
		}
	}
	return a.DisplayName
}

// jiraName は {"name": "..."} か {"value": "..."} の中身。
func jiraName(b json.RawMessage) string {
	var v struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}
	if json.Unmarshal(b, &v) == nil {
		if v.Name != "" {
			return v.Name
		}
		return v.Value
	}
	return ""
}

// jiraText は文字列、{"value": …}、または Jira Cloud の説明文の形（ADF：入れ子の content と text）を文字にする。
func jiraText(b json.RawMessage) string {
	if len(b) == 0 || string(b) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(b, &s) == nil {
		return s
	}
	if n := jiraName(b); n != "" {
		return n
	}
	var node any
	if json.Unmarshal(b, &node) != nil {
		return ""
	}
	var out strings.Builder
	var walk func(any)
	walk = func(n any) {
		m, ok := n.(map[string]any)
		if !ok {
			return
		}
		if t, ok := m["text"].(string); ok {
			out.WriteString(t)
		}
		if c, ok := m["content"].([]any); ok {
			for _, x := range c {
				walk(x)
			}
		}
		switch m["type"] {
		case "paragraph", "heading", "listItem", "hardBreak":
			out.WriteString("\n")
		}
	}
	walk(node)
	return strings.TrimSpace(out.String())
}
