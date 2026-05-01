package ui

import (
	"image"
	"image/png"
	"os"

	"nrmforge/internal/imageproc"
	"nrmforge/internal/state"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

func WindowSize() fyne.Size {
	return fyne.NewSize(1200, 700)
}

func makeImage() *canvas.Image {
	img := canvas.NewImageFromResource(nil)
	img.FillMode = canvas.ImageFillContain
	img.ScaleMode = canvas.ImageScaleSmooth
	return img
}

func BuildUI(a fyne.App, w fyne.Window, s *state.AppState) {

	origView := makeImage()
	heightView := makeImage()
	normalView := makeImage()

	status := widget.NewLabel("Load an image to begin")

	var content *fyne.Container

	update := func() {
		if s.Img == nil {
			return
		}

		s.Height = imageproc.Height(s.Img)
		s.Normal = imageproc.NormalFromHeight(s.Height, s.Strength)

		origView.Image = s.Img
		origView.Refresh()

		heightView.Image = s.Height
		heightView.Refresh()

		normalView.Image = s.Normal
		normalView.Refresh()

		if content != nil {
			content.Refresh()
		}

		status.SetText("Updated height + normal maps")
	}

	slider := widget.NewSlider(0.5, 10)
	slider.Value = s.Strength

	slider.OnChanged = func(v float64) {
		s.Strength = v
		update()
	}

	openBtn := widget.NewButton("📂 Open Image", func() {
		openDialog := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			defer rc.Close()

			img, err := png.Decode(rc)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}

			s.Img = img
			status.SetText("Image loaded")
			update()

		}, w)

		openDialog.SetFilter(storage.NewExtensionFileFilter([]string{".png"}))
		openDialog.Show()
	})

	saveBtn := widget.NewButton("💾 Save Outputs", func() {
		if s.Height == nil || s.Normal == nil {
			return
		}

		save := func(img image.Image, name string) error {
			f, err := os.Create(name)
			if err != nil {
				return err
			}
			defer f.Close()
			return png.Encode(f, img)
		}

		if err := save(s.Height, "height.png"); err != nil {
			dialog.ShowError(err, w)
			return
		}
		if err := save(s.Normal, "normal.png"); err != nil {
			dialog.ShowError(err, w)
			return
		}

		status.SetText("Saved height.png + normal.png")
	})

	topBar := container.NewHBox(
		openBtn,
		saveBtn,
		widget.NewLabel("Strength"),
		slider,
	)

	left := container.NewVBox(widget.NewLabel("Original"), origView)
	mid := container.NewVBox(widget.NewLabel("Height Map"), heightView)
	right := container.NewVBox(widget.NewLabel("Normal Map"), normalView)

	split := container.NewHSplit(
		container.NewHSplit(left, mid),
		right,
	)
	split.Offset = 0.66

	content = container.NewBorder(
		topBar,
		status,
		nil,
		nil,
		split,
	)

	w.SetContent(content)
}