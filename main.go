package main

import (
	"embed"
	"fmt"
	"image/color"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

//go:embed res/*.png
var assets embed.FS

const (
	screenWidth   = 320
	screenHeight  = 180
	runFrameCount = 4
	ticksPerFrame = 6
)

var runnerImage *ebiten.Image

type Game struct {
	runFrames []*ebiten.Image
	tick      int
}

func (g *Game) Update() error {
	g.tick++
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{60, 70, 90, 255})

	frame := (g.tick / ticksPerFrame) % len(g.runFrames)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(screenWidth/2-8, screenHeight/2-8)
	screen.DrawImage(g.runFrames[frame], op)

}

func (g *Game) Layout(w, h int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	g := &Game{}

	for i := 1; i <= runFrameCount; i++ {
		path := fmt.Sprintf("res/run%d.png", i)
		img, _, err := ebitenutil.NewImageFromFileSystem(assets, path)
		if err != nil {
			log.Fatal(err)
		}
		g.runFrames = append(g.runFrames, img)
	}

	ebiten.SetWindowSize(screenWidth*4, screenHeight*4)
	ebiten.SetWindowTitle("Run animation test 1")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
