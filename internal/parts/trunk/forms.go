package trunk

import (
	"math"

	"github.com/HighSkai/bitsai/internal/canvas"
	"github.com/HighSkai/bitsai/internal/palette"
	"github.com/HighSkai/bitsai/internal/parts"
)

// The styles that are more than one curving stem: trunks that hang over the
// rim, fan out, split, stand in groups or climb over a stone.

var stone = palette.ID("stone")

// openSide is +1 when the pot has more room right of the tree, else -1.
func openSide(a *parts.Anchors) float64 {
	if float64(a.PlantX) > float64(a.PotL+a.PotR)/2 {
		return -1
	}
	return 1
}

var curvy = []float64{0, 0.1, 0.3, 0.5, 0.68, 0.85, 1}

// cascade leans toward the rim, spills over it and falls beside the pot in
// gentle zig-zags toward its foot (cascade), or reaches out just below the
// rim (semi-cascade). A short head rises from the bend, and pads grow
// outward from the falling trunk, sized to the room beside the pot.
type cascade struct{ semi bool }

func (s cascade) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = 1.2 * treeH(g, by) // cascades sit low, so they can afford more size
	T, r0 := a.TreeH, 0.9*baseR(a)
	a.Drop = a.RimY + a.PotH - 2

	// over the nearer rim; a tree at the center picks a side
	d, mid := 1.0, float64(a.PotL+a.PotR+1)/2
	if bx < mid-1 || (bx <= mid+1 && r.IntN(2) == 0) {
		d = -1
	}
	// u measures outward from edge, where the columns beside the pot begin;
	// room is how far the canvas goes beyond it
	edge, room := float64(a.PotR+2), float64(c.W-a.PotR-2)
	if d < 0 {
		edge, room = float64(a.PotL-2), float64(a.PotL-2)
	}
	room *= g.Budget // a regrown tree keeps closer to the pot
	x := func(u float64) float64 { return edge + d*u }
	u := func(x float64) float64 { return d * (x - edge) }

	rim, run := float64(a.RimY), x(0)-bx
	rise := (0.12 + 0.06*r.Float64()) * T
	spine, amp := math.Max(0.3*r0+1.5, 0.1*room), math.Min(3, 0.12*room)
	ut := spine + 0.5*amp
	if s.semi {
		ut = math.Max(spine, math.Min(spine+0.45*room, room-4))
	}
	// the tip pad sits just outside the tip; with its twigs and blossoms it
	// reaches about 1.9 pad widths and 3 px further out, so a narrow canvas
	// gets a small one, or none
	tipW := math.Min(0.15*T, math.Min((room-ut-3)/1.9, (ut-0.5)/0.4))
	tipY := float64(a.Drop) - 0.62*math.Max(2, tipW) - 0.5
	if s.semi {
		tipY = math.Min(tipY, rim+math.Max(2, 0.3*float64(a.PotH)))
	}
	r3, drop := 0.6*r0, tipY-rim
	ctrl := []canvas.P{
		{X: bx, Y: by, R: r0},
		{X: bx + 0.35*run, Y: by - 0.7*rise, R: 0.85 * r0},
		{X: bx + 0.75*run, Y: by - rise, R: 0.72 * r0},
		{X: x(r3 - 1), Y: rim - r3 - 1.5, R: r3},
	}
	m := 2
	switch {
	case s.semi:
	case drop >= 12:
		m = 4
	case drop >= 7:
		m = 3
	}
	for k := 1; k <= m; k++ {
		f := float64(k) / float64(m)
		uk := spine + amp*float64(k%2)*(0.7+0.6*r.Float64())
		if s.semi {
			uk = spine + (ut-spine)*f
		}
		if k == m {
			uk = ut
		}
		ctrl = append(ctrl, canvas.P{X: x(uk), Y: rim + drop*f, R: math.Max(0.9, 0.55*r0*(1-f)+0.9*f)})
	}
	stem(c, ctrl, T*0.5, r0, g.Mat)
	// the head: a short upright shoot from the bend
	bend := ctrl[2]
	hx, hy := bend.X-d*0.06*T, bend.Y-(0.22+0.08*r.Float64())*T
	canvas.Tube(c, canvas.Spline([]canvas.P{{X: bend.X, Y: bend.Y, R: 0.6 * bend.R}, {X: (bend.X + hx) / 2, Y: (bend.Y + hy) / 2, R: math.Max(0.8, 0.4*bend.R)}, {X: hx, Y: hy, R: 0.7}}, 0.5), g.Mat, parts.DepthTrunk)
	roots(g, bx, r0)
	finish(g)

	// fit scales an outward branch at x so its pad stays on the canvas: a pad
	// and its twigs reach about 1.45 branch lengths and 3 px out, and the
	// longest branch is about 1.2·TreeH·(0.5 − 0.3t) at scale 1
	fit := func(x, t, most float64) float64 {
		return math.Max(0.1, math.Min(most, (room-u(x)-3)/1.45/(1.2*T*(0.5-0.3*t))))
	}
	// a branch back over the pot, one behind the head and one outward over
	// the rim, where the trunk stands clear of the soil
	up, over := ctrl[1], ctrl[3]
	ox, oy := (bend.X+over.X)/2, (bend.Y+over.Y)/2
	for _, sk := range []parts.Socket{
		{X: up.X, Y: up.Y, Side: -int(d), Thick: up.R, T: 0.15, Scale: 0.7},
		{X: (bend.X + hx) / 2, Y: (bend.Y + hy) / 2, Thick: 0.5 * bend.R, T: 0.3, Scale: 0.5},
		{X: ox, Y: oy, Side: int(d), Thick: over.R, T: 0.3, Scale: fit(ox, 0.3, 0.6)},
	} {
		if sk.Y < float64(a.Floor(int(sk.X))) {
			a.Sockets = append(a.Sockets, sk)
		}
	}
	// outward branches from the falling trunk
	for k, p := range ctrl[4 : len(ctrl)-1] {
		t := 0.35 + 0.4*float64(k)/float64(m)
		a.Sockets = append(a.Sockets, parts.Socket{X: p.X, Y: p.Y, Side: int(d), Thick: p.R, T: t, Scale: fit(p.X, t, 1.5)})
	}
	a.Crowns = append(a.Crowns, parts.Crown{X: hx, Y: hy + 1, W: 0.17 * T})
	if tipW >= 1.5 {
		a.Crowns = append(a.Crowns, parts.Crown{X: x(ut + 0.6*tipW), Y: tipY, W: tipW})
	}
	a.Bark = g.Mat
}

// broom rises straight to a fork, then splits into a fan of stems whose
// crowns make one rounded dome.
type broom struct{}

func (broom) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = treeH(g, by)
	T := a.TreeH
	h, r0 := 0.86*T, baseR(a)
	fork := h * (0.3 + 0.08*r.Float64())
	fx, fy, rf := bx+r.Float64()-0.5, by-fork, 0.5*r0+0.45
	stem(c, []canvas.P{{X: bx, Y: by, R: r0}, {X: (bx + fx) / 2, Y: by - fork/2, R: (r0 + rf) / 2}, {X: fx, Y: fy, R: rf}}, h, r0, g.Mat)
	n := 5 + r.IntN(3)
	for i := range n {
		v := (float64(i)+0.5)/float64(n)*2 - 1
		ang := v*0.8 + (r.Float64()-0.5)*0.15
		l := (h - fork) * (0.72 + 0.28*math.Cos(ang)) * (0.9 + 0.15*r.Float64())
		mx, my := fx+math.Sin(ang*1.15)*l*0.5, fy-math.Cos(ang*1.15)*l*0.5
		ex, ey := fx+math.Sin(ang)*l, fy-math.Cos(ang)*l
		canvas.Tube(c, canvas.Spline([]canvas.P{{X: fx, Y: fy, R: rf * 0.8}, {X: mx, Y: my, R: math.Max(0.8, rf*0.5)}, {X: ex, Y: ey, R: 0.7}}, 0.5), g.Mat, parts.DepthTrunk)
		side := 0
		if math.Abs(v) > 0.2 {
			side = int(math.Copysign(1, v))
		}
		a.Sockets = append(a.Sockets, parts.Socket{X: mx, Y: my, Side: side, Thick: rf * 0.5, T: 0.6, Scale: 0.4})
		a.Crowns = append(a.Crowns, parts.Crown{X: ex, Y: ey + 1, W: 0.1 * T})
	}
	roots(g, bx, r0)
	finish(g)
	a.Bark = g.Mat
}

// clump grows stems from one base that fan apart, the tallest in the middle;
// with two stems, the smaller one leans to the open side of the pot. Each
// stem's front branches grow away from the others.
type clump struct{ stems int } // 0 picks three or five

func (s clump) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = treeH(g, by)
	T, r0, open := a.TreeH, baseR(a), openSide(a)
	n := s.stems
	if n == 0 {
		n = 3 + 2*r.IntN(2)
	}
	for k := n - 1; k >= 0; k-- { // smaller stems first, so the main one is in front
		dir, rank, ratio, from := 0.0, float64((k+1)/2), 1.0, 0.45
		if k > 0 {
			dir = open * float64(1-2*((k+1)%2)) // open side, then the other, alternating
			ratio, from = 1-0.18*rank-0.06*r.Float64(), 0.3
		}
		spread := dir * rank * 0.2
		if n == 2 { // a double trunk: the pair parts at the base
			dir = [2]float64{-open, open}[k]
			spread = dir * [2]float64{0.05, 0.28}[k]
			ratio, from = [2]float64{1, 0.68 + 0.1*r.Float64()}[k], 0.35
		}
		h, rk := 0.86*T*ratio, 0.85*r0*math.Pow(ratio, 1.2)
		x0 := bx + dir*math.Min(rank, 1)*r0*0.4
		ctrl, sides := bend(r, x0, by, h, rk, spread*h, 0.05*h, float64(1-2*r.IntN(2)), curvy)
		if dir != 0 {
			for i := range sides {
				if sides[i] != 0 {
					sides[i] = int(dir)
				}
			}
		}
		stem(c, ctrl, h, rk, g.Mat)
		addSockets(a, ctrl, sides, curvy, from, float64(a.Base.Y), ratio)
		top := ctrl[len(ctrl)-1]
		a.Crowns = append(a.Crowns, parts.Crown{X: math.Floor(top.X) + 0.5, Y: math.Floor(top.Y) + 1, W: 0.18 * T * ratio})
	}
	roots(g, bx, r0)
	finish(g)
	a.Bark = g.Mat
}

// grove plants several trees across the pot (forest), or raises them from one
// trunk lying along the soil (raft). The tallest stands at the planting point
// and the others shrink toward the rims.
type grove struct{ raft bool }

func (s grove) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = treeH(g, by)
	T, r0 := a.TreeH, baseR(a)
	l, rt := float64(a.OpenL)+2.5, float64(a.OpenR)-1.5
	n := 5 + 2*r.IntN(2)
	if s.raft {
		n = 3 + r.IntN(3)
	}
	n = max(3, min(n, int((rt-l)/3)+1)) // trunks at least 3 px apart
	xs := make([]float64, n)
	main := 0
	for i := range xs {
		xs[i] = l + (rt-l)*(float64(i)+0.5+(r.Float64()-0.5)*0.4)/float64(n)
		if math.Abs(xs[i]-bx) < math.Abs(xs[main]-bx) {
			main = i
		}
	}
	xs[main] = bx
	half := math.Max(bx-l, rt-bx)
	ground := func(x float64) float64 { return float64(a.Ground(int(math.Floor(x)))) }

	rl := math.Max(1.5, 0.6*r0) // the raft's trunk, lying with most of it above the soil
	if s.raft {
		var log []canvas.P
		x0, x1 := math.Max(xs[0]-2, float64(a.OpenL+1)+rl), math.Min(xs[n-1]+2, float64(a.OpenR)-rl)
		for x := x0; x <= x1+0.01; x += 2 {
			log = append(log, canvas.P{X: x, Y: ground(x) + 0.5 - 0.4*rl, R: rl})
		}
		canvas.Tube(c, log, g.Mat, parts.DepthTrunk)
	}
	order := make([]int, 0, n) // smallest first, so taller trees stand in front
	for i := range n {
		if i != main {
			order = append(order, i)
		}
	}
	order = append(order, main)
	for _, i := range order {
		off := (xs[i] - bx) / half
		ratio := 1.0
		if i != main {
			ratio = math.Max(0.35, 0.92-0.45*math.Pow(math.Abs(off), 0.9)-0.1*r.Float64())
		}
		h, rk, y0 := 0.9*T*ratio, math.Max(0.9, 0.55*r0*ratio), ground(xs[i])+1
		scale := 0.45 * ratio
		if s.raft {
			h, rk, y0, scale = 0.84*T*ratio, math.Max(0.9, 0.5*r0*ratio), y0-0.5-0.4*rl, 0.55*ratio
		}
		ctrl, sides := bend(r, xs[i], y0, h, rk, off*0.12*h, 0.03*h, float64(1-2*r.IntN(2)), curvy)
		stem(c, ctrl, h, rk, g.Mat)
		addSockets(a, ctrl, sides, curvy, 0.35, math.Floor(y0)-1, scale)
		top := ctrl[len(ctrl)-1]
		a.Crowns = append(a.Crowns, parts.Crown{X: math.Floor(top.X) + 0.5, Y: math.Floor(top.Y) + 1, W: 0.13 * T * ratio})
	}
	finish(g)
	a.Bark = g.Mat
}

// rock perches the tree on a stone; its roots clasp the stone, two along its
// outline and one down its face, on their way to the soil.
type rock struct{}

func (rock) generate(g *parts.Gen) {
	a, r, c := g.A, g.R, g.C
	bx, by := float64(a.Base.X)+0.5, float64(a.Base.Y)+1
	a.TreeH = treeH(g, by)
	T, r0 := a.TreeH, 0.75*baseR(a)
	hw := math.Min(float64(a.OpenR-a.OpenL)*(0.3+0.06*r.Float64()), math.Min(bx-float64(a.OpenL), float64(a.OpenR+1)-bx)-1)
	rh := hw * (1.1 + 0.3*r.Float64())
	p1, p2 := r.Float64()*6, r.Float64()*6
	ground := func(x float64) float64 { return float64(a.Ground(int(math.Floor(x)))) + 1 }
	top := func(x float64) float64 { // the stone's top edge at x; the soil off the stone
		v := (x - bx) / hw
		if math.Abs(v) >= 1 {
			return ground(x)
		}
		bump := 1 + 0.1*math.Sin(3.1*v+p1) + 0.07*math.Sin(7.3*v+p2)
		return ground(x) - rh*math.Pow(1-v*v, 0.4)*bump
	}

	sc := canvas.New(c.W, c.H)
	for x := int(bx - hw); x <= int(bx+hw); x++ {
		t := top(float64(x) + 0.5)
		for y := int(math.Ceil(t)); y < int(ground(float64(x)+0.5)); y++ {
			v := (float64(x) + 0.5 - bx) / hw
			w := (float64(y) + 0.5 - t) / math.Max(1, ground(float64(x)+0.5)-t)
			sc.Set(x, y, stone, canvas.Shade(-0.7*v+1.1*(0.4-w)), parts.DepthRock)
		}
	}
	for range 2 + r.IntN(2) { // cracks
		x := bx + (r.Float64()-0.5)*hw
		for y := top(x) + 1.5 + 2*r.Float64(); y < ground(x)-1; y++ {
			sc.Restyle(int(x), int(y), palette.Deep)
			x += r.Float64()*1.4 - 0.7
		}
	}
	canvas.Outline(sc)

	ty := math.Floor(top(bx)) + 0.5
	h := 0.86*T - (by - ty)
	ctrl, sides := bend(r, bx, ty, h, r0, 0, 0.08*h*(1+0.6*r.Float64()), float64(1-2*r.IntN(2)), curvy)
	stem(c, ctrl, h, r0, g.Mat)
	inner := float64(1 - 2*r.IntN(2))
	for _, root := range []struct{ d, reach float64 }{{-1, 1.1}, {1, 1.1}, {inner, 0.3 + 0.25*r.Float64()}} {
		ex := bx + root.d*hw*root.reach
		var pts []canvas.P
		for k := 0; k <= 10; k++ {
			f := float64(k) / 10
			x := bx + root.d*0.3*r0 + f*(ex-bx-root.d*0.3*r0)
			y := top(x) - 0.2   // along the outline
			if root.reach < 1 { // down the face
				y = ty + (ground(ex)-ty)*math.Pow(f, 1.4)
			}
			pts = append(pts, canvas.P{X: x, Y: y, R: r0*0.4*(1-f) + 0.55*f})
		}
		canvas.Tube(c, pts, g.Mat, parts.DepthTrunk)
	}
	finish(g)
	canvas.Composite(c, sc) // behind the roots

	addSockets(a, ctrl, sides, curvy, 0, math.Floor(ty), 1)
	a.Base.Y = int(math.Floor(ty)) // the tree stands on the stone, so foliage stays above it
	tp := ctrl[len(ctrl)-1]
	a.Crowns = append(a.Crowns, parts.Crown{X: math.Floor(tp.X) + 0.5, Y: math.Floor(tp.Y) + 1, W: 0.18 * T})
	a.Bark = g.Mat
}
