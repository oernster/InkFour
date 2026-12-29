package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"

	"inkfour/internal/application"
	"inkfour/internal/domain/four"
	"inkfour/internal/ui/look"
)

// games is the list of those kept.
func (p *Painter) games(g *page, d *application.Desk) {
	const each, top, narrowH, listTop, apart, narrowPx = 8, 148, 110, 278, 14, 38
	w := g.W - 2*gamepage.Margin
	columns := pick(g.Wide, 2, 1)
	h := pick(g.Wide, 236, 186)
	v := d.Games(each)
	g.Titled("Games", application.Name, p.mark)
	for i, c := range v.Narrowed {
		g.Push(gamepage.Across(rect(gamepage.Margin, top, w, narrowH), len(v.Narrowed), i, apart), gamepage.Choice(c), narrowPx, canvas.SansBold, application.Narrow, i)
	}
	if v.None != "" {
		g.Tell(v.None, g.W/2, g.H/2, w, saidPx, saidStep, 2, canvas.SansBold, canvas.Middle)
	}
	for i, r := range v.Rows {
		p.kept(g, r, gamepage.Across(rect(gamepage.Margin, listTop+i/columns*(h+apart), w, h), columns, i%columns, 20))
	}
	p.turns(g, v.Listing, "the latest first")
	g.Along(home)
}

// kept is a game in the list: how it stands beside how it ended.
func (p *Painter) kept(g *page, r application.Row, box image.Rectangle) {
	const in, less, howPx, whoPx, whatPx = 20, 34, 42, 38, 34
	g.Box(box, 4)
	g.Spot(box, application.OpenGame, r.ID)
	size := r.Board.Size
	room := look.Extent(four.Standard, (box.Dy()-less)/four.Standard.Rows)
	cell := (box.Dy() - less) / size.Rows
	for look.Extent(size, cell).X > room.X {
		cell--
	}
	b := look.Extent(size, cell)
	p.small(g, r.Board, r.Starter, box.Min.X+in+(room.X-b.X)/2, box.Min.Y+(box.Dy()-b.Y)/2, cell)
	x, y := box.Min.X+room.X+2*in+8, (box.Min.Y+box.Max.Y)/2
	wide := box.Max.X - x - in
	g.Names(r.How, x, y-34, wide, howPx, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
	g.Names(r.Who, x, y+18, wide, whoPx, gamepage.Said, canvas.Sans, theme.Black, canvas.Start)
	g.Fit(r.What, x, y+66, wide, whatPx, gamepage.Label, canvas.Sans, theme.Black, canvas.Start)
}

// turns are the arrows through a list of several pages with what of it shows.
func (p *Painter) turns(g *page, l application.Listing, order string) {
	const up, w, h, px = 112, 140, 96, 38
	if l.Of == 0 {
		return
	}
	y := g.H - gamepage.Foot - up
	g.Say(fmt.Sprintf("%d to %d of %d, %s", l.From+1, l.To, l.Of, order), g.W/2, y+62, g.W-2*(w+2*gamepage.Margin), px, canvas.Sans, canvas.Middle)
	if l.Pages > 1 {
		g.Step(rect(gamepage.Margin, y, w, h), -1, false, l.Page > 0, application.Turn, l.Page-1)
		g.Step(rect(g.W-gamepage.Margin-w, y, w, h), 1, false, l.Page < l.Pages-1, application.Turn, l.Page+1)
	}
}

// players is the list of them.
func (p *Painter) players(g *page, d *application.Desk) {
	const top, h, step, addW, px, ratePx, restPx = 214, 168, 184, 520, 48, 58, 34
	each := pick(g.Wide, 4, 7)
	title, of, l := d.Everyone(each)
	w := g.W - 2*gamepage.Margin
	g.Titled(title, application.Name, p.mark)
	g.Say("Rating on "+four.Standard.Name()+" without a clock", gamepage.Margin, 192, w, 36, canvas.SansBold, canvas.Start)
	for i, s := range of {
		r := rect(gamepage.Margin, top+i*step, w, h)
		g.Box(r, 4)
		g.Spot(r, application.OpenPlayer, s.ID)
		g.Names([]ink.Words{s.Name}, r.Min.X+40, r.Min.Y+74, w-420, px, gamepage.Said, canvas.SansBold, theme.Black, canvas.Start)
		says := s.Played
		if s.How != "" {
			says += ": " + s.How
		}
		g.Say(says, r.Min.X+40, r.Min.Y+128, w-420, 38, canvas.Sans, canvas.Start)
		g.Say(fmt.Sprint(s.Rating), r.Max.X-50, r.Min.Y+80, 300, ratePx, canvas.SansBold, canvas.End)
		g.Say(s.Rated, r.Max.X-50, r.Min.Y+130, 300, restPx, canvas.Sans, canvas.End)
	}
	y := top + min(each, len(of))*step + 10
	if l.Pages > 1 {
		y = top + each*step + 10
		const side, arrowW, arrowH = 280, 110, 100
		g.Step(rect(g.W-gamepage.Margin-side, y, arrowW, arrowH), -1, false, l.Page > 0, application.Turn, l.Page-1)
		g.Step(rect(g.W-gamepage.Margin-arrowW, y, arrowW, arrowH), 1, false, l.Page < l.Pages-1, application.Turn, l.Page+1)
		g.Say(fmt.Sprintf("%d to %d of %d", l.From+1, l.To, l.Of), g.W-gamepage.Margin-side-30, y+62, 400, 36, canvas.Sans, canvas.End)
	}
	g.Button(rect(gamepage.Margin, y, addW, buttonH), "Add a player", false, buttonPx, application.AddPlayer, 0)
	g.Tell("Ratings are worked out on this tablet from its own games. They mean nothing beyond it. Games against the computer, with a guest or with help do not count.",
		gamepage.Margin, y+170, w, 36, 48, 3, canvas.Sans, canvas.Start)
	g.Along(home)
}

// figures is a table of how games ended.
func (p *Painter) figures(g *page, title string, of []application.Figures, x, y, w int) {
	const row, headPx, namePx, px = 64, 34, 36, 38
	g.Say(title, x, y, w, 42, canvas.SansBold, canvas.Start)
	g.Panel(rect(x, y+20, w, row*(len(of)+1)), 0, 3, theme.White, theme.Black)
	line := func(y int, st canvas.Style, px int, of ...string) {
		for i, s := range of {
			g.Say(s, x+w-30-165*(len(of)-1-i), y, 150, px, st, canvas.End)
		}
	}
	line(y+64, canvas.SansBold, headPx, "games", "won", "drawn", "lost")
	for i, f := range of {
		at := y + 128 + i*row
		g.Rule(x, x+w, at-44, 2, theme.Line)
		g.Say(f.Name, x+20, at, w-700, namePx, canvas.Sans, canvas.Start)
		line(at, canvas.Sans, px, fmt.Sprint(f.Games), fmt.Sprint(f.Won), fmt.Sprint(f.Drawn), fmt.Sprint(f.Lost))
	}
}

// player is the page of one of them.
func (p *Painter) player(g *page, v application.PlayerView) {
	const top, foot, buttonW, apart = 200, 116, 366, 20
	w := g.W - 2*gamepage.Margin
	col := pick(g.Wide, (w-gamepage.Margin)/2, w)
	g.Names([]ink.Words{v.Name}, g.W/2, 70, g.W-420, 64, gamepage.Said, canvas.SerifBold, theme.Black, canvas.Middle)
	g.Titled("", application.Name+", a player", p.mark)
	p.figures(g, "Against people", v.People, gamepage.Margin, top, col)
	second := pick(g.Wide, image.Pt(gamepage.Margin+col+gamepage.Margin, top), image.Pt(gamepage.Margin, 540))
	p.figures(g, "Against the computer", v.Computer, second.X, second.Y, col)
	y := pick(g.Wide, 640, 960)
	g.Say("Local rating, "+v.Kind, gamepage.Margin, y, w, 42, canvas.SansBold, canvas.Start)
	box := rect(160, y+40, w-160, 330)
	p.ratings(g, v, box)
	g.Tell(v.Says, gamepage.Margin, box.Max.Y+96, w, 34, 45, 2, canvas.Sans, canvas.Start)

	type button struct {
		label string
		act   Act
	}
	of := []button{{"Change name", application.Rename}, {"Board: " + v.Size, application.OtherSize}, {v.Clock, application.OtherClock}}
	if v.Games {
		of = append(of, button{"Their games", application.TheirGames})
	}
	at := g.H - gamepage.Foot - foot
	for i, b := range of {
		g.Button(rect(gamepage.Margin+i*(buttonW+apart), at, buttonW, buttonH), b.label, false, buttonPx, b.act, 0)
	}
	g.Along(home, toolFor(application.GoPlayers, ""))
}

// ratings draws a player's rating after each game.
func (p *Painter) ratings(g *page, v application.PlayerView, box image.Rectangle) {
	const side, dot, px, marksMost = 60, 13, 32, 5
	g.Panel(box, 0, 3, theme.White, theme.Black)
	low, high := v.Ratings[0], v.Ratings[0]
	for _, r := range v.Ratings {
		low, high = min(low, r), max(high, r)
	}
	step := 10
	for (high-low)/step+2 > marksMost {
		step *= 2
	}
	low, high = (low/step)*step, (high/step+1)*step
	at := func(r int) int { return box.Max.Y - (2*(r-low)+step)*box.Dy()/(2*(high-low+step)) }
	for r := low; r <= high; r += step {
		g.Rule(box.Min.X+3, box.Max.X-3, at(r), 2, theme.Line)
		g.Say(fmt.Sprint(r), box.Min.X-14, at(r)+11, 110, px, canvas.Sans, canvas.End)
	}
	var line [][2]float64
	for i, r := range v.Ratings {
		line = append(line, [2]float64{float64(box.Min.X + side + i*(box.Dx()-2*side)/max(1, len(v.Ratings)-1)), float64(at(r))})
	}
	g.Polyline(line, 6, same(theme.Black))
	for i, q := range line {
		g.Disc(q[0], q[1], dot, theme.Black)
		g.Disc(q[0], q[1], dot-5, theme.Cyan)
		says := "start"
		if n := v.First + i; n > 0 {
			says = fmt.Sprintf("game %d", n)
		}
		g.Say(says, int(q[0]), box.Max.Y+42, 180, px, canvas.Sans, canvas.Middle)
	}
}

// rows are what a name is typed with.
var rows = []string{"1234567890", "qwertyuiop", "asdfghjkl'", "zxcvbnm"}

// naming is where a name is written; the box to write it in is answered, none where it is typed.
func (p *Painter) naming(g *page, v application.NamingView) *writing.Box {
	const top, boxH, line, toolsTop, toolW, namePx = 240, 400, 100, 664, 420, 96
	w := min(g.W-2*gamepage.Margin, wide)
	x := (g.W - w) / 2
	g.Titled(v.Title, application.Name, p.mark)
	area := rect(x, top, w, boxH)
	b := &writing.Box{Sheet: writing.Sheet{Area: area, Scale: 1}, Look: writing.BoxLook{Px: namePx, Step: namePx, Most: 1, Inside: 60, Rule: line, Over: 10}}
	if v.Types {
		const keysTop = 790
		g.Say("Type the name", x, 214, w, 44, canvas.SansBold, canvas.Start)
		keys.Typed(g.Canvas, area, v.Name.Typed, namePx)
		of := keys.Board(image.Pt(x, keysTop), w, rows)
		keys.Draw(g.Canvas, of)
		for i, k := range of {
			g.Spot(k.Box, application.Key, i)
		}
		b = nil
	} else {
		const plateTop = 904
		g.Say("Write the name with the pen", x, 214, w, 44, canvas.SansBold, canvas.Start)
		g.Box(area, 5)
		b.Fill(g.Img, p.fonts, v.Name, area)
		g.Say("On the player's plate", x, 880, w, 40, canvas.SansBold, canvas.Start)
		g.Seat(rect(x, plateTop, seatW, seatH), gamepage.Plate{Name: v.Name, Under: "first"}, p.piece(g, four.First))
		g.Tell("The name is kept as it was written. A typed name is kept as text. Either can be changed later.", x, 1134, w, 36, 48, 2, canvas.Sans, canvas.Start)
	}
	g.Button(rect(x+toolW+20, toolsTop, toolW, buttonH), pick(v.Types, "Write it instead", "Type it instead"), false, buttonPx, application.TypeName, 0)
	if !v.Name.Empty() {
		g.Button(rect(x, toolsTop, toolW, buttonH), "Rub out", false, buttonPx, application.ClearName, 0)
	}
	g.Button(rect((g.W-wideStart)/2, g.H-gamepage.Foot-startUp, wideStart, startH), "Keep", true, startPx, application.KeepName, 0)
	g.Along(home, toolFor(application.GoPlayers, ""))
	return b
}

// Name draws part of the box a name is written in again.
func (p *Painter) Name(frame *image.RGBA, b writing.Box, w ink.Words, part image.Rectangle) {
	b.Fill(frame, p.fonts, w, part)
}

// Typed is what key i of the page a name is typed on enters.
func (p *Painter) Typed(i int) (types string, deletes bool) {
	k := keys.Board(image.Point{}, screens.ShortSide, rows)[i]
	return k.Types, k.Does == keys.Delete
}
