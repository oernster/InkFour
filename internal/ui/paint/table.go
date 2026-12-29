package paint

import (
	"image"
	"strconv"
	"strings"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/theme"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// Sizes on a game's page.
const (
	band              = 100 // over the board and under it, where a column still answers
	numberDown        = 62
	numberPx          = 48
	panelX, panelW    = 1610, 510 // all that is beside the board on its side
	boardRoom         = 1530
	saidPx, saidStep  = 44, 54
	keyPx, keyStep    = 30, 40
	buttonH, buttonPx = 100, 40
	seatH, seatStep   = 160, 176
	seatW, seatApart  = 762, 778
	seatsTop          = 146
	wide              = 1540 // what a page upright has between its margins
)

var tools = map[application.Act]tool{
	application.GoHome:      home,
	application.TakeBack:    {Sign: gamepage.TakeBack, Label: "Take back"},
	application.TryMove:     {Sign: gamepage.Try, Label: "Try a move"},
	application.Pause:       {Sign: gamepage.Pause, Label: "Pause"},
	application.Resign:      {Sign: gamepage.Resign, Label: "Resign"},
	application.GoGames:     {Sign: gamepage.List, Label: "Games"},
	application.Notes:       {Sign: gamepage.Pencil, Label: "Notes"},
	application.PlayTried:   {Sign: gamepage.Tick, Label: "Play this move"},
	application.LeaveTrying: {Sign: gamepage.Cross, Label: "Back to the game"},
	application.GoPlayers:   {Sign: gamepage.Person, Label: "Players"},
}

func toolFor(a application.Act, again string) tool {
	if a == application.Rematch {
		return tool{Sign: gamepage.Again, Label: again, Act: a}
	}
	t := tools[a]
	t.Act = a
	return t
}

// table draws a game: the board as large as it goes with all else beside it, else over it and under it.
func (p *Painter) table(g *page, d *application.Desk) {
	v := d.Table()
	if v.Covered {
		p.paused(g, v)
		return
	}
	var along []tool
	for _, a := range v.Tools {
		along = append(along, toolFor(a, d.Again()))
	}
	if g.Wide {
		p.beside(g, v, along)
		return
	}
	if v.Trying { // upright its buttons are tools and the way home is through the game
		along = along[1:]
		for _, b := range v.Buttons {
			along = append(along, toolFor(b.Act, ""))
		}
		v.Buttons = nil
	}
	p.over(g, v, along)
}

func (p *Painter) seats(g *page, v application.Table, x, y, w, across, down int) {
	for i, s := range v.Plates {
		p.seat(g, rect(x+i*across, y+i*down, w, seatH), s, four.Side(i))
	}
}

func (p *Painter) seat(g *page, r image.Rectangle, s application.Plate, side four.Side) {
	g.Seat(r, gamepage.Plate{Name: s.Name, Under: s.Under, Clock: s.Clock, Tag: s.Tag, Strong: s.Tag != ""}, p.piece(g, side))
}

func (p *Painter) beside(g *page, v application.Table, along []tool) {
	const top, tall, words, title, titlePx, info, infoPx = 26, 96, 20, 74, 50, 116, 32
	size := look.Extent(v.Board.Size, look.Full(v.Board.Size))
	p.board(g, v, image.Pt(gamepage.Margin+(boardRoom-size.X)/2, (g.H-size.Y)/2+4))
	x := g.Mark(p.mark, panelX, top, tall) + words
	g.Say(v.Title, x, title, panelX+panelW-x, titlePx, canvas.SerifBold, canvas.Start)
	g.Fit(v.Info, x, info, panelX+panelW-x, infoPx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
	p.seats(g, v, panelX, seatsTop, panelW, 0, seatStep)

	const saidTop, mostSaid, afterSaid, buttonStep, buttonGap, mostKey = 556, 4, 34, 114, 20, 5
	px := saidPx
	for _, less := range []int{saidPx - 1, saidPx - 2} { // where that saves a line
		if len(g.Wrapped(v.Said, panelW, mostSaid, less, canvas.SansBold)) < len(g.Wrapped(v.Said, panelW, mostSaid, px, canvas.SansBold)) {
			px = less
		}
	}
	y := g.Tell(v.Said, panelX, saidTop, panelW, px, saidStep, mostSaid, canvas.SansBold, canvas.Start) + 2
	if v.Trying || v.Steps > 0 || len(v.Buttons) > 0 {
		y += buttonGap - 2 - saidPx/2
	}
	if v.Steps > 0 {
		p.steps(g, v, rect(panelX, y, panelW, stepH))
		y += stepH + afterSaid + keyPx/2
	}
	for _, b := range v.Buttons {
		g.Button(rect(panelX, y, panelW, buttonH), b.Label, b.Strong, buttonPx, b.Act, 0)
		y += buttonStep
	}
	if len(v.Buttons) > 0 {
		y += afterSaid
	}
	for _, s := range []string{v.Beside, v.Key} {
		if s != "" {
			y = g.Tell(s, panelX, y, panelW, keyPx, keyStep, mostKey, canvas.Sans, canvas.Start) + keyStep/4
		}
	}
	const foot = 1590
	g.Down(panelX, foot-gamepage.ToolStep*(len(along)+1), panelW, along...)
	g.Bars(2080, 1550)
}

func (p *Painter) over(g *page, v application.Table, along []tool) {
	const said, saidLarge, buttons, single, boardTop, boardTall, key, keyFirst, keyDown = 374, 46, 418, 520, 530, 1320, 1984, 1962, 38
	g.Titled(v.Title, v.Info, p.mark)
	p.seats(g, v, gamepage.Margin, seatsTop, seatW, seatApart, 0)
	g.Fit(v.Said, g.W/2, said, wide, saidLarge, gamepage.Said, canvas.SansBold, theme.Black, canvas.Middle)
	size := look.Extent(v.Board.Size, look.Full(v.Board.Size))
	p.board(g, v, image.Pt((g.W-size.X)/2, boardTop+(boardTall-size.Y)/2))
	if v.Steps > 0 {
		p.steps(g, v, rect(gamepage.Margin+300, buttons, wide-600, stepH))
	}
	switch row := rect(gamepage.Margin, buttons, wide, buttonH); len(v.Buttons) {
	case 1:
		b := v.Buttons[0]
		g.Button(rect((g.W-single)/2, buttons, single, buttonH), b.Label, b.Strong, buttonPx, b.Act, 0)
	case 2:
		for i, b := range v.Buttons {
			g.Button(gamepage.Across(row, 2, i, 20), b.Label, b.Strong, buttonPx, b.Act, 0)
		}
	}
	says := strings.TrimSpace(v.Beside + " " + v.Key)
	if g.StyledWidth(says, keyPx, canvas.Sans) <= wide {
		g.Fit(says, g.W/2, key, wide, gamepage.Said, keyPx, canvas.Sans, theme.Black, canvas.Middle)
	} else {
		g.Tell(says, g.W/2, keyFirst, wide, keyPx, keyDown, 2, canvas.Sans, canvas.Middle)
	}
	g.Along(along...)
}

const stepH = 96

// steps are the arrows through the moves of a game that ended: to its start, back, on and to its end.
func (p *Painter) steps(g *page, v application.Table, r image.Rectangle) {
	for i, s := range []struct {
		way, to int
		end     bool
	}{{-1, 0, true}, {-1, v.Step - 1, false}, {1, v.Step + 1, false}, {1, v.Steps, true}} {
		leads := v.Step > 0
		if s.way > 0 {
			leads = v.Step < v.Steps
		}
		g.Step(gamepage.Across(r, 4, i, 14), s.way, s.end, leads, application.Step, s.to)
	}
}

// board draws the board at its full size with its numbers. Where it is live, each column answers from the arrow
// over it to its number.
func (p *Painter) board(g *page, v application.Table, at image.Point) {
	b := look.Placed{At: at, Size: v.Board.Size, Cell: look.Full(v.Board.Size)}
	foot := at.Y + look.Extent(b.Size, b.Cell).Y
	p.art.Board(g.Canvas, b, p.look, look.Shown{Board: v.Board, Swap: v.Starter == 1, Ring: true, Ghost: v.Ghost})
	for i := range b.Size.Columns {
		from, to := b.Column(i)
		m := (from + to) / 2
		g.Say(strconv.Itoa(i+1), m, foot+numberDown, b.Cell, numberPx, canvas.SansBold, canvas.Middle)
		if !v.Live {
			continue
		}
		g.Spot(image.Rect(from, at.Y-band, to, foot+band-6), application.Column, i)
		switch {
		case i == v.Ghost:
			const dropPx, up = 44, 34
			g.Panel(rect(from+6, at.Y-band+4, b.Cell-12, band-12), 10, 1, theme.Black, theme.Black)
			g.StyledText("Drop", m, at.Y-up, dropPx, canvas.SansBold, theme.White, canvas.Middle)
		case v.Board.Height(i) < b.Size.Rows:
			x, y := float64(m), float64(at.Y)
			g.Polygon([][2]float64{{x - 24, y - 62}, {x + 24, y - 62}, {x, y - 26}}, theme.Black)
		}
	}
}

// paused covers the board while the clocks stand.
func (p *Painter) paused(g *page, v application.Table) {
	const (
		down, bar, tall, off                    = 30, 44, 90, 50 // the sign, its place in hundredths of the page
		title, titlePx, said, saidPx            = 200, 64, 270, 40
		seats, seatsLeft, across, plateW        = 330, 720, 740, 700
		button, buttonW, buttonTall, buttonSize = 560, 660, 110, 50
		why, whyPx                              = 740, 38
	)
	g.Titled(v.Title, v.Info, p.mark)
	m, y := g.W/2, g.H*down/100
	for _, x := range []int{m - off, m + off} {
		g.Fill(rect(x-bar/2, y-tall, bar, 2*tall), theme.Black)
	}
	g.Say("Paused", m, y+title, g.W, titlePx, canvas.SerifBold, canvas.Middle)
	g.Say(v.Said, m, y+said, wide, saidPx, canvas.Sans, canvas.Middle)
	p.seats(g, v, m-seatsLeft, y+seats, plateW, across, 0)
	for _, b := range v.Buttons {
		g.Button(rect(m-buttonW/2, y+button, buttonW, buttonTall), b.Label, b.Strong, buttonSize, b.Act, 0)
	}
	if v.Beside != "" {
		g.Say(v.Beside, m, y+why, wide, whyPx, canvas.Sans, canvas.Middle)
	}
	g.Along(home)
}

// front is the first page: the game to go on with, else a new one, beside the ways to the others.
func (p *Painter) front(g *page, d *application.Desk) {
	const top, space, apart, titlePx = 150, 20, 20, 58
	v := d.Front()
	g.Titled(application.Name, application.Motto, p.mark)
	low := g.H - gamepage.Foot - space
	r := pick(g.Wide, image.Rect(gamepage.Margin, top, 1000, low), rect(gamepage.Margin, top, wide, 860))
	rest := pick(g.Wide, image.Rect(1020, top, 2120, low), image.Rect(gamepage.Margin, top+880, gamepage.Margin+wide, low))
	g.Box(r, 5)
	cell := pick(g.Wide, 118, 104)
	if v.Open == nil {
		g.Spot(r, application.GoNew, 0)
		g.Say("New game", (r.Min.X+r.Max.X)/2, r.Min.Y+74, r.Dx(), titlePx, canvas.SerifBold, canvas.Middle)
		b := four.New(four.Standard)
		p.small(g, b, 0, (r.Min.X+r.Max.X-look.Extent(b.Size, cell).X)/2, r.Min.Y+pick(g.Wide, 116, 100), cell)
		g.Say("Two people or the computer", (r.Min.X+r.Max.X)/2, r.Min.Y+pick(g.Wide, 960, 810), r.Dx(), saidPx, canvas.SansBold, canvas.Middle)
	} else {
		p.goesOn(g, v, r, cell)
	}

	type tile struct {
		name, under string
		act         Act
		mark        func(*page, image.Rectangle)
	}
	var tiles []tile
	if v.Open != nil {
		tiles = append(tiles, tile{"New game", "two people or the computer", application.GoNew, p.newMark})
	}
	if v.Games != "" {
		tiles = append(tiles, tile{"Games", v.Games, application.GoGames, p.gamesMark})
	}
	tiles = append(tiles, tile{"Players", v.Players, application.GoPlayers, p.playersMark},
		tile{"Equipment", "3 looks", application.GoEquipment, p.looksMark}, tile{"How to play", "4 short pages", application.GoHow, p.howMark})
	odd := len(tiles) % 2
	rows := (len(tiles) + 1) / 2
	w, h := (rest.Dx()-apart)/2, (rest.Dy()-(rows-1)*apart)/rows
	for i, t := range tiles {
		at, tw := i+odd, w
		if i == 0 && odd == 1 {
			at, tw = 0, rest.Dx()
		}
		box := rect(rest.Min.X+at%2*(w+apart), rest.Min.Y+at/2*(h+apart), tw, h)
		g.Box(box, 4)
		g.Spot(box, t.act, 0)
		t.mark(g, rect(box.Min.X+24, box.Min.Y+20, tw-48, h-148))
		m := (box.Min.X + box.Max.X) / 2
		g.Say(t.name, m, box.Max.Y-72, tw, 50, canvas.SansBold, canvas.Middle)
		g.Fit(t.under, m, box.Max.Y-24, tw-30, 36, gamepage.Label, canvas.Sans, theme.Black, canvas.Middle)
	}
	g.Along()
}

// goesOn is the panel of the game to go on with.
func (p *Painter) goesOn(g *page, v application.FrontView, r image.Rectangle, cell int) {
	const px, namePx, morePx = 38, 44, 34
	g.Spot(r, application.GoOn, 0)
	m := (r.Min.X + r.Max.X) / 2
	g.Say("Continue", m, r.Min.Y+74, r.Dx(), 58, canvas.SerifBold, canvas.Middle)
	b := v.Open.Board
	size := look.Extent(b.Size, cell)
	stand := look.Extent(four.Standard, cell) // the room there is for a board
	for size.Y > stand.Y || size.X > stand.X {
		cell--
		size = look.Extent(b.Size, cell)
	}
	bold := func(of []ink.Words, x, y, room int, a canvas.Anchor) {
		g.Names(of, x, y, room, namePx, gamepage.Said, canvas.SansBold, theme.Black, a)
	}
	if g.Wide {
		p.small(g, b, v.Open.Starter, m-size.X/2, r.Min.Y+116+(stand.Y-size.Y)/2, cell)
		bold(v.Open.Who, m, r.Min.Y+960, r.Dx()-40, canvas.Middle)
		g.Fit(v.Turn[0]+", "+v.Turn[1], m, r.Min.Y+1018, r.Dx()-40, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Middle)
		g.Fit(v.Turn[2], m, r.Min.Y+1072, r.Dx()-40, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Middle)
		if v.More != "" {
			g.Say(v.More, m, r.Min.Y+1150, r.Dx()-40, morePx, canvas.Sans, canvas.Middle)
		}
		return
	}
	p.small(g, b, v.Open.Starter, r.Min.X+40+(stand.X-size.X)/2, r.Min.Y+126+(stand.Y-size.Y)/2, cell)
	x := r.Min.X + stand.X + 90
	room := r.Max.X - x - 40
	bold(append(v.Open.Who[:1:1], typed(" against")), x, r.Min.Y+220, room, canvas.Start)
	bold(v.Open.Who[2:], x, r.Min.Y+276, room, canvas.Start)
	for i, s := range v.Turn {
		g.Fit(s, x, r.Min.Y+360+i*52, room, px, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
	}
	if v.More != "" {
		g.Tell(v.More, x, r.Min.Y+560, room, morePx, 45, 3, canvas.Sans, canvas.Start)
	}
}
