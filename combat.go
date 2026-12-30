package main

import (
	"fmt"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// the engine
// image loading
// "just pressed" input

const lunge = 1.5 //forward pixels per tick while slashing

type AttackFrame struct {
	ticks        int     // how long an attack lasts
	handX, handY float64 // hand position
	angle        float64 // blade direction, 0=right, -90=up
	slash        int     // 0=no slash, 1=slash1, 2=slash2
	alpha        float32 //slash opacity
}

var strike = [...]AttackFrame{
	{5, 3, 7, -160, 0, 0},   // ready
	{4, 3, 5, -125, 0, 0},   // lift
	{7, 4, 1, -105, 0, 0},   // overhead pause
	{2, 13, 6, -20, 1, 1},   // fast slash
	{7, 13, 10, 40, 2, 0.5}, // impact
	{5, 12, 10, 55, 0, 0},   // recover
}

var (
	bodies  [len(strike)]*ebiten.Image
	slashes [2]*ebiten.Image
	sword   *ebiten.Image
)

type Attack struct {
	active bool // is a strike happening
	frame  int  //which strike are we on
	tick   int  //time spent on that frame
}

func loadImage(name string) *ebiten.Image {
	img, _, err := ebitenutil.NewImageFromFileSystem(assets, "res/"+name+".png")
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func loadCombat() {
	for i := range bodies {
		bodies[i] = loadImage(fmt.Sprintf("strike%d", i+1))
	}
	for i := range slashes {
		slashes[i] = loadImage(fmt.Sprintf("slash%d", i+1))
	}
	sword = loadImage("sword1")
}

func (a *Attack) Update(canStart, cancel, facingLeft bool) (bool, float64) {
	if cancel {
		*a = Attack{}
		return false, 0
	}

	if !a.active {
		if !canStart || !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			return false, 0
		}
		a.active = true
	} else {
		a.tick++
		if a.tick >= strike[a.frame].ticks {
			a.tick = 0
			a.frame++
			if a.frame == len(strike) {
				*a = Attack{}
				return false, 0
			}
		}
	}

	vx := 0.0
	if strike[a.frame].slash == 1 { // only lunge during the first slash
		vx = lunge
		if facingLeft {
			vx = -lunge
		}
	}
	return true, vx

}

func place(op *ebiten.DrawImageOptions, x, y float64, left bool) {
	if left {
		op.GeoM.Scale(-1, 1)             //mirror
		op.GeoM.Translate(spriteSize, 0) //shift back over to the player
	}
	op.GeoM.Translate(x, y)
}

func (a *Attack) Draw(screen *ebiten.Image, x, y float64, left bool) {
	f := strike[a.frame] // copy the current frame data

	//body
	body := &ebiten.DrawImageOptions{}
	place(body, x, y, left)
	screen.DrawImage(bodies[a.frame], body)

	//slash
	if f.slash > 0 {
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-8, -16) // 40x40 offset from the player position
		place(op, x, y, left)
		op.ColorScale.ScaleAlpha(f.alpha) // transparency
		screen.DrawImage(slashes[f.slash-1], op)
	}

	// sword
	blade := &ebiten.DrawImageOptions{}
	blade.GeoM.Translate(-3.5, -12.5)                 // move grip from (3,12) to (0,0)
	blade.GeoM.Rotate((f.angle + 45) * math.Pi / 180) // sprite already rotated at -45
	blade.GeoM.Translate(f.handX+0.5, f.handY+0.5)    // move grip into hand
	place(blade, x, y, left)
	screen.DrawImage(sword, blade)
}
