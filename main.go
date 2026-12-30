package main

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

//go:embed res/*.png
var assets embed.FS

const (
	screenWidth   = 320
	screenHeight  = 180
	runFrameCount = 4
	ticksPerFrame = 6
	spriteSize    = 16
	speed         = 1.5 //pixels moved per tick
	runTicks      = 6   //ticks per run frame
	idleTicks     = 30  //ticks per idle frame
	gravity       = 0.25
	jumpSpeed     = 5.0
	groundY       = 82.0
	dashSpeed     = 4.0 // pixels per tick while rolling
	dashDuration  = 12  // 4 frames × 4 ticks
)

type State int

const (
	Idle State = iota // counts up from 0, so Idle is 0
	Running
	Jumping
	Crouching
	Dashing
	Attacking
)

type Animation struct {
	frames []*ebiten.Image
	ticks  int  //how long each image shows
	loop   bool //repeat or hold the last frame
}

var runnerImage *ebiten.Image

type Game struct {
	animations    [6]Animation
	state         State   //player state
	x, y          float64 // player pos
	vy            float64 // vertical speed -1 is up
	facingLeft    bool
	tick          int
	dashTimer     int
	airDashedUsed bool
	attack        Attack // zero value means not attacking
}

func (g *Game) Update() error {
	onGround := g.y >= groundY
	crouching := onGround && (ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS))

	vx := 0.0
	if !crouching {
		if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
			vx -= speed
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
			vx += speed
		}
	}

	if onGround {
		g.airDashedUsed = false
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyShiftLeft) && !g.airDashedUsed && g.dashTimer == 0 {
		g.dashTimer = dashDuration // start the countdown
		if !onGround {
			g.airDashedUsed = true // spend it
		}
	}

	dashing := g.dashTimer > 0 // true while time is left
	if dashing {
		g.dashTimer--  // use up one tick
		vx = dashSpeed // "=" replaces the walking speed
		if g.facingLeft {
			vx = -dashSpeed // negative means left
		}
	}

	attacking, step := g.attack.Update(onGround && !crouching, dashing, g.facingLeft)
	if attacking {
		vx = step
	}

	if vx != 0 {
		g.facingLeft = vx < 0 // remember the direction
	}

	jump := inpututil.IsKeyJustPressed(ebiten.KeySpace) ||
		inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) ||
		inpututil.IsKeyJustPressed(ebiten.KeyW)

	if jump && onGround && !crouching && !dashing && !attacking { // no jumping mid-dash
		g.vy = -jumpSpeed // upward
	}

	if dashing {
		g.vy = 0 // no rising or falling, so the dash goes straight
	} else {
		g.vy += gravity // normal fall, resumes after the dash
	}
	g.x = max(0, min(g.x+vx, screenWidth-spriteSize))
	g.y += g.vy
	if g.y >= groundY {
		g.y = groundY
		g.vy = 0
	}

	newState := Idle
	switch {
	case dashing:
		newState = Dashing
	case attacking:
		newState = Attacking
	case g.y < groundY:
		newState = Jumping
	case crouching:
		newState = Crouching
	case vx != 0:
		newState = Running
	}

	if newState != g.state {
		g.state = newState
		g.tick = 0 // restart animation
	} else {
		g.tick++
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{60, 70, 90, 255})

	//floor
	floor := image.Rect(0, int(groundY)+15, screenWidth, screenHeight)
	screen.SubImage(floor).(*ebiten.Image).Fill(color.RGBA{80, 110, 70, 255})

	if g.state == Attacking {
		g.attack.Draw(screen, g.x, g.y, g.facingLeft)
		return
	}

	anim := g.animations[g.state]
	i := g.tick / anim.ticks
	if anim.loop {
		i %= len(anim.frames)
	} else {
		i = min(i, len(anim.frames)-1)
	}

	op := &ebiten.DrawImageOptions{}

	if g.facingLeft {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(spriteSize, 0)
	}
	op.GeoM.Translate(g.x, g.y)
	screen.DrawImage(anim.frames[i], op)

}

func (g *Game) Layout(w, h int) (int, int) {
	return screenWidth, screenHeight
}

func loadFrames(name string, count int) []*ebiten.Image {
	var frames []*ebiten.Image
	for i := 1; i <= count; i++ {
		path := fmt.Sprintf("res/%s%d.png", name, i)
		img, _, err := ebitenutil.NewImageFromFileSystem(assets, path)
		if err != nil {
			log.Fatal(err)
		}
		frames = append(frames, img)
	}
	return frames
}

func main() {
	g := &Game{
		x: 152,
		y: groundY,
	}

	g.animations[Idle] = Animation{loadFrames("idle", 2), 30, true}
	g.animations[Running] = Animation{loadFrames("run", 4), 6, true}
	g.animations[Crouching] = Animation{loadFrames("crouch", 1), 8, false}
	g.animations[Jumping] = Animation{loadFrames("jump", 1), 8, false}
	g.animations[Dashing] = Animation{loadFrames("dash", 3), 4, false}

	ebiten.SetWindowSize(screenWidth*4, screenHeight*4)
	ebiten.SetWindowTitle("Rouglike")
	loadCombat()
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
