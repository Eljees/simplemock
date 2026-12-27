package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInterfaceVisitor(t *testing.T) {
	const source = `package sample
import "io"

type Service interface {
	Copy(io.Reader, io.Reader) error
}`

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "sample.go", source, 0)
	require.NoError(t, err)
	info := &types.Info{
		Uses: make(map[*ast.Ident]types.Object),
		Defs: make(map[*ast.Ident]types.Object),
	}
	conf := types.Config{Importer: importer.Default()}
	pkg, err := conf.Check("sample", fset, []*ast.File{file}, info)
	require.NoError(t, err)

	spec := file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	method := spec.Type.(*ast.InterfaceType).Methods.List[0].Type.(*ast.FuncType)
	reader := method.Params.List[0].Type.(*ast.SelectorExpr).Sel
	builtin := method.Results.List[0].Type
	ioPkg := pkg.Imports()[0]

	for _, tc := range []struct {
		name string
		node ast.Node
		want []*types.Package
	}{
		{"use of imported type", reader, []*types.Package{ioPkg}},
		{"definition of local type", spec.Name, []*types.Package{pkg}},
		{"builtin has no package", builtin, nil},
		{"walk interface and deduplicate packages", spec, []*types.Package{pkg, ioPkg}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := &interfaceVisitor{info: info, pkgs: make(map[*types.Package]struct{})}
			ast.Walk(v, tc.node)
			require.Len(t, v.pkgs, len(tc.want))
			for _, want := range tc.want {
				require.Contains(t, v.pkgs, want)
			}
		})
	}
}
