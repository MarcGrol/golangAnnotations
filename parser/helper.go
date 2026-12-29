package parser

import (
	"go/ast"
	"go/token"
)

func extractComments(commentGroup *ast.CommentGroup) []string {
	lines := make([]string, 0)
	if commentGroup != nil {
		for _, comment := range commentGroup.List {
			lines = append(lines, comment.Text)
		}
	}
	return lines
}

func extractTag(basicLit *ast.BasicLit) string {
	if basicLit != nil {
		return basicLit.Value
	}
	return ""
}

// go/parser leaves Doc and Comment unset on function parameters.
// Recover the adjacent groups before extracting the operation's fields.
func attachParameterComments(fset *token.FileSet, file *ast.File) {
	comments := ast.NewCommentMap(fset, file, file.Comments)
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncType)
		if !ok {
			return true
		}
		for _, field := range fn.Params.List {
			for _, group := range comments[field] {
				if group.Pos() <= fn.Params.Opening || group.End() >= fn.Params.Closing {
					continue
				}
				switch {
				case group.End() < field.Pos() && fset.Position(group.End()).Line+1 == fset.Position(field.Pos()).Line:
					field.Doc = group
				case group.Pos() > field.End() && fset.Position(group.Pos()).Line == fset.Position(field.End()).Line:
					field.Comment = group
				}
			}
		}
		return true
	})
}
