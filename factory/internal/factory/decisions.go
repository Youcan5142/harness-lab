package factory

import (
	"os"
	"strings"
	"time"
)

// DecisionLog はファクトリーが下した判断の記録（decisions.tsv）。1行1判断で、追記だけ。
// 列：ts・phase・decision・why・evidence・result。evidence は説明文ではなく、エビデンスファイルへの指し示し。
// 考え方は pstack の show-me-your-work（Lauren Tan、MIT）から。人は表を上から読めば、何をなぜしたかと、そのエビデンスにたどり着ける。
type DecisionLog struct {
	Path string
	Now  func() time.Time
}

var tsvCell = strings.NewReplacer("\t", " ", "\r", " ", "\n", " ")

// Add は1行足す。表計算ソフトで開いたときに式として動かないよう、= + - @ で始まるセルの頭に ' を付ける。
func (l *DecisionLog) Add(phase, decision, why, evidence, result string) {
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	_, err := os.Stat(l.Path)
	f, e := os.OpenFile(l.Path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if e != nil {
		return
	}
	defer f.Close()
	if err != nil {
		_, _ = f.WriteString("ts\tphase\tdecision\twhy\tevidence\tresult\n")
	}
	cells := []string{now().UTC().Format(time.RFC3339), phase, decision, why, evidence, result}
	for i, c := range cells {
		c = tsvCell.Replace(c)
		if c != "" && strings.ContainsAny(c[:1], "=+-@") {
			c = "'" + c
		}
		cells[i] = c
	}
	_, _ = f.WriteString(strings.Join(cells, "\t") + "\n")
}
