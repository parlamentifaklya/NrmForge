package main

import (
	"fmt"
	"nrmforge/internal/state"
	"nrmforge/internal/ui"
	"os"

	"fyne.io/fyne/v2/app"
)

func main() {
	f, _ := os.Create("debug.log")
	defer f.Close()
	fmt.Fprintln(f, "STEP 1: starting")

	a := app.New()
	fmt.Fprintln(f, "STEP 2: app created")

	w := a.NewWindow("NRM Forge - Height & Normal Map Tool")
	fmt.Fprintln(f, "STEP 3: window created")

	appState := &state.AppState{Strength: 2.0}
	ui.BuildUI(a, w, appState)
	fmt.Fprintln(f, "STEP 4: UI built")

	w.Resize(ui.WindowSize())
	w.ShowAndRun()
	fmt.Fprintln(f, "STEP 5: after ShowAndRun")
}