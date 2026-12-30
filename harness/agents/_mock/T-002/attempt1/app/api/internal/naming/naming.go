// Package naming はカメラ名の付け方。
package naming

import (
	"fmt"
	"strconv"
)

// Sequence は prefix-001 の形の名前を count 個返す（接頭辞のチェックを忘れている）。
func Sequence(prefix string, start, count, digits int) ([]string, error) {
	if count <= 0 {
		return nil, fmt.Errorf("count は1以上です")
	}
	if last := start + count - 1; len(strconv.Itoa(last)) > digits {
		return nil, fmt.Errorf("番号 %d は %d 桁に入りません", last, digits)
	}
	out := make([]string, count)
	for i := range out {
		out[i] = fmt.Sprintf("%s-%0*d", prefix, digits, start+i)
	}
	return out, nil
}
