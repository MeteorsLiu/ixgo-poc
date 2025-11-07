package tts

import "tts/pkgs/a"

const GopPackage = true

type FormulaApp struct{}

func (f *FormulaApp) OnBuild(fn func(m a.Matrix) (any, error)) {}

func Gopt_FormulaApp_Main(this any) {}
