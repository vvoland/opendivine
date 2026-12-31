// SPDX-License-Identifier: GPL-3.0-only

package mainmenu

import (
	"image"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"grono.dev/opendivine/internal/game/gamedata"
)

// Installation help must work without the game's fonts or GUI assets.
type missingGame struct {
	font    *menuFont
	failure *gamedata.NotFound
	status  string
}

const helpWidth, helpHeight = 760, 420

var reportButton = image.Rect(210, 305, 550, 351)

func ShowMissingGame(failure *gamedata.NotFound) error {
	font, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return err
	}

	ebiten.SetWindowTitle("OpenDivine - Game files not found")
	ebiten.SetWindowSize(helpWidth, helpHeight)

	return ebiten.RunGame(&missingGame{failure: failure, font: newMenuFont(font)})
}

func (*missingGame) Layout(_, _ int) (int, int) { return helpWidth, helpHeight }

func (m *missingGame) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	hover := image.Pt(ebiten.CursorPosition()).In(reportButton)
	if hover {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}

	if hover && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		if err := openDraft(m.failure.IssueURL()); err != nil {
			log.Printf("open issue draft: %v", err)

			m.status = "Browser unavailable. Visit the address above to report the issue."
		} else {
			m.status = "Review the draft in your browser before submitting."
		}
	}

	return nil
}

func (m *missingGame) Draw(screen *ebiten.Image) {
	line := func(y, size int, text string) {
		img := m.font.textImage(text, size)

		col := colHover
		if size > 18 {
			col = colNormal
		}

		drawTinted(screen, img, (helpWidth-img.Bounds().Dx())/2, y, col)
	}
	line(22, 26, "OpenDivine could not find Divine Divinity")
	line(65, 17, m.failure.Reason)
	line(115, 17, "Install the original game from Steam or GOG, then try again.")
	line(145, 17, "For a custom location, use -gamedata with the folder containing div.exe.")
	line(198, 17, "Already installed? Please report this on GitHub.")
	line(226, 16, "Include your system, game store and install folder. Hide your username.")
	line(258, 16, gamedata.IssuesURL)

	border := colNormal
	if image.Pt(ebiten.CursorPosition()).In(reportButton) {
		border = colHover
	}

	screen.SubImage(reportButton).(*ebiten.Image).Fill(border)
	screen.SubImage(reportButton.Inset(1)).(*ebiten.Image).Clear()
	line(312, 22, "Open GitHub issue draft")

	if m.status == "" {
		line(365, 15, "Enter opens a draft for review. Esc closes this window.")
	} else {
		line(365, 15, m.status)
	}
}
