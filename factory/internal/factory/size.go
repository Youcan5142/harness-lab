package factory

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 大きさのチェック（go-size）：関数の長さ・分岐の数（循環的複雑度）・引数の数に上限を置く。
// AI は動くまで足し続けるので、関数が長く・分岐が多くなりやすい。上限を超えたら、どう直すかを添えて返す
// （Martin Fowler のサイトの「Maintainability sensors for coding agents」が ESLint の max-lines-per-function・
// complexity・max-params で同じことをしている。Go は追加の道具なしで、標準ライブラリの go/ast で数える）。

// SizeConfig は harness/factory.json の size。
type SizeConfig struct {
	Files         []string `json:"files"`
	Except        []string `json:"except"`
	MaxFuncLines  int      `json:"maxFuncLines"`
	MaxComplexity int      `json:"maxComplexity"`
	MaxParams     int      `json:"maxParams"`
	// Allow は、上限を超えているのを今は見逃す関数（「ファイル:関数名」）。ラチェット（減らす一方）：
	// 載っている関数が上限の中に収まったら、一覧から消すまで落とす。新しく超えた関数は載せずに分ける
	Allow []string `json:"allow"`
}

func (c SizeConfig) withDefaults() SizeConfig {
	if len(c.Files) == 0 {
		c.Files = []string{"**/*.go"}
	}
	if len(c.Except) == 0 {
		c.Except = []string{"**/*_test.go", "factory/**"}
	}
	if c.MaxFuncLines == 0 {
		c.MaxFuncLines = 60
	}
	if c.MaxComplexity == 0 {
		c.MaxComplexity = 12
	}
	if c.MaxParams == 0 {
		c.MaxParams = 5
	}
	return c
}

// FuncSize は1つの関数の大きさ。
type FuncSize struct {
	File       string
	Line       int
	Name       string
	Lines      int
	Complexity int
	Params     int
}

func (g *Gate) goSize() *Step {
	start := time.Now()
	s := &Step{ID: "go-size", Title: "関数の大きさ（長さ・分岐・引数）"}
	defer func() { s.Seconds = time.Since(start).Seconds() }()
	cfg := g.Config.Size.withDefaults()
	list, _ := Git(g.Root, "ls-files", "--cached", "--others", "--exclude-standard", "--", "*.go")
	n := 0
	allowed := map[string]bool{}
	for _, a := range cfg.Allow {
		allowed[a] = false // 見つかって、まだ超えていたら true
	}
	debt := 0
	for _, rel := range strings.Fields(list) {
		if !MatchAny(cfg.Files, rel) || MatchAny(cfg.Except, rel) {
			continue
		}
		sizes, err := funcSizes(filepath.Join(g.Root, rel))
		if err != nil {
			continue // 書き方の間違いは go build と go vet が知らせる
		}
		for _, f := range sizes {
			n++
			var over []string
			if f.Lines > cfg.MaxFuncLines {
				over = append(over, fmt.Sprintf("%d 行（上限 %d）", f.Lines, cfg.MaxFuncLines))
			}
			if f.Complexity > cfg.MaxComplexity {
				over = append(over, fmt.Sprintf("分岐 %d（上限 %d）", f.Complexity, cfg.MaxComplexity))
			}
			if f.Params > cfg.MaxParams {
				over = append(over, fmt.Sprintf("引数 %d 個（上限 %d）", f.Params, cfg.MaxParams))
			}
			key := rel + ":" + f.Name
			if _, ok := allowed[key]; ok && len(over) > 0 {
				allowed[key] = true
				debt++
				continue
			}
			if len(over) > 0 {
				s.Details = append(s.Details, fmt.Sprintf("%s:%d %s が %s", rel, f.Line, f.Name, strings.Join(over, "、")))
			}
		}
	}
	for _, key := range sortedKeys(allowed) {
		if !allowed[key] {
			s.Details = append(s.Details, fmt.Sprintf("%s はもう上限の中（か、なくなった）。size.allow から消す（一覧は減らす一方）", key))
		}
	}
	s.OK = len(s.Details) == 0
	ok := fmt.Sprintf("%d 個の関数すべて上限の中", n)
	if debt > 0 {
		ok += fmt.Sprintf("（見逃し中の借り %d 個。減らす一方）", debt)
	}
	s.Summary = summary(s, ok, fmt.Sprintf("上限を超えた関数・消し忘れ %d 件", len(s.Details)))
	return s
}

// funcSizes は Go のファイルの関数ごとの大きさを数える。分岐の数は 1 + if・for・case・&&・|| の数。
func funcSizes(path string) ([]FuncSize, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, err
	}
	var out []FuncSize
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		name := fn.Name.Name
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			name = recvName(fn.Recv.List[0].Type) + "." + name
		}
		params := 0
		for _, p := range fn.Type.Params.List {
			if len(p.Names) == 0 {
				params++
			}
			params += len(p.Names)
		}
		out = append(out, FuncSize{
			Line:       fset.Position(fn.Pos()).Line,
			Name:       name,
			Lines:      fset.Position(fn.End()).Line - fset.Position(fn.Pos()).Line + 1,
			Complexity: complexity(fn.Body),
			Params:     params,
		})
	}
	return out, nil
}

func recvName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvName(t.X)
	case *ast.IndexExpr:
		return recvName(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

func complexity(body ast.Node) int {
	c := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.FuncLit:
			return false // 関数の中の無名関数は、その関数の分岐に数えない
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			c++
		case *ast.CaseClause:
			if t.List != nil { // default は数えない
				c++
			}
		case *ast.CommClause:
			if t.Comm != nil {
				c++
			}
		case *ast.BinaryExpr:
			if t.Op == token.LAND || t.Op == token.LOR {
				c++
			}
		}
		return true
	})
	return c
}
