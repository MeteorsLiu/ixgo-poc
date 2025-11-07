package main

import (
	"github.com/goplus/ixgo"
	"github.com/goplus/ixgo/xgobuild"
)

func main() {
	ctx := ixgo.NewContext(0)

	s, err := xgobuild.BuildDir(ctx, "../demo")

	if err != nil {
		panic(err)
	}

	pkg, err := ctx.LoadFile("main.go", s)

	if err != nil {
		panic(err)
	}

	_, err = ixgo.NewInterp(ctx, pkg)

	if err != nil {
		panic(err)
	}
}

func init() {
	xgobuild.RegisterClassFileType("_llar.gox", "FormulaApp", nil, "tts")

}
