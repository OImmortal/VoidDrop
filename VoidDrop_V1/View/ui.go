package view

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

// Peças de tela. A largura acompanha o terminal (teto de 66 colunas).
//
// Tela nova:
//
//	view.ClearTerminal()
//	view.ShowLogo()
//	view.Show(view.ToneAccent, "Arquivo a caminho",
//	    view.Line{Label: "Arquivo", Value: nome, Badge: true},
//	    view.Line{Value: "A outra máquina já pode gravar os chunks."},
//	)
//	view.Hint("Enter encerra a sessão.")
//	view.StartStatus("Enviando")
//	defer view.StopStatus()
//
// Para um bloco fora desse molde, use view.CurrentScheme e as constantes Hex*.

const (
	panelMaxColumns = 66
	panelMinColumns = 22
	innerFloor      = 12
)

var (
	uiMu         sync.Mutex
	statusStop   chan struct{}
	terminalSize = detectColumns
)

func detectColumns() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width < 1 {
		return 60
	}
	return width
}

func panelColumns() int {
	columns := terminalSize()
	if columns > panelMaxColumns {
		return panelMaxColumns
	}
	if columns < panelMinColumns {
		return panelMinColumns
	}
	return columns
}

func contentWidth(columns int) int {
	width := columns - 2
	if width < innerFloor+2 {
		return innerFloor + 2
	}
	return width
}

// Show desenha um painel. Se houver um status na linha atual, ele para
// antes do painel para não misturar as duas saídas.
func Show(tone Tone, title string, rows ...Line) {
	uiMu.Lock()
	defer uiMu.Unlock()
	stopStatusLocked()
	fmt.Println(renderBlock(panelColumns(), tone, title, rows))
}

// Hint escreve uma linha curta, abaixo do painel, na cor secundária.
func Hint(text string) {
	uiMu.Lock()
	defer uiMu.Unlock()

	maxWidth := contentWidth(panelColumns()) - 2
	if maxWidth < 8 {
		maxWidth = 8
	}
	style := lipgloss.NewStyle().Foreground(CurrentScheme().Hint).Width(maxWidth)
	fmt.Println(style.Render(text))
}

// StartStatus anima uma linha de espera. Uma chamada nova substitui a anterior.
func StartStatus(message string) {
	uiMu.Lock()
	stopStatusLocked()
	stop := make(chan struct{})
	statusStop = stop
	uiMu.Unlock()

	go runStatus(stop, message)
}

// StopStatus encerra a animação e limpa a linha.
func StopStatus() {
	uiMu.Lock()
	defer uiMu.Unlock()
	stopStatusLocked()
}

func stopStatusLocked() {
	if statusStop == nil {
		return
	}
	close(statusStop)
	statusStop = nil
	fmt.Print("\r\033[K")
}

func runStatus(stop <-chan struct{}, message string) {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	ticker := time.NewTicker(90 * time.Millisecond)
	defer ticker.Stop()

	i := 0
	for {
		uiMu.Lock()
		if statusStop != stop {
			uiMu.Unlock()
			return
		}
		line := lipgloss.NewStyle().
			Foreground(CurrentScheme().Status).
			Render(frames[i] + " " + fitStatus(message))
		fmt.Printf("\r%s\033[K", line)
		uiMu.Unlock()

		select {
		case <-stop:
			return
		case <-ticker.C:
			i = (i + 1) % len(frames)
		}
	}
}

func fitStatus(message string) string {
	room := terminalSize() - 4
	if room < 8 {
		room = 8
	}
	if lipgloss.Width(message) <= room {
		return message
	}
	return truncateWidth(message, room-1) + "…"
}

func renderBlock(columns int, tone Tone, title string, rows []Line) string {
	scheme := CurrentScheme()
	content := contentWidth(columns)
	inner := content - 2

	var parts []string
	if title != "" {
		titleStyle := lipgloss.NewStyle().Foreground(scheme.Title).Bold(true).Width(inner)
		parts = append(parts, titleStyle.Render(title))
	}
	if len(rows) > 0 && title != "" {
		parts = append(parts, "")
	}
	for _, row := range rows {
		parts = append(parts, renderLine(inner, scheme, row))
	}

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(scheme.border(tone)).
		Padding(0, 1).
		Width(content)

	return box.Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func renderLine(maxWidth int, scheme Scheme, row Line) string {
	if row.Badge {
		return renderBadge(maxWidth, scheme, row)
	}

	parts := make([]string, 0, 2)
	if row.Label != "" {
		parts = append(parts, row.Label)
	}
	if row.Value != "" {
		parts = append(parts, row.Value)
	}
	text := strings.Join(parts, " ")
	return lipgloss.NewStyle().Foreground(scheme.Body).Width(maxWidth).Render(text)
}

func renderBadge(maxWidth int, scheme Scheme, row Line) string {
	label := ""
	if row.Label != "" {
		label = lipgloss.NewStyle().Foreground(scheme.Label).Render(row.Label + " ")
	}

	valueMax := maxWidth - lipgloss.Width(label) - 2
	if valueMax < 1 {
		valueMax = 1
	}

	badge := lipgloss.NewStyle().
		Foreground(scheme.BadgeFG).
		Background(scheme.BadgeBG).
		Bold(true).
		Padding(0, 1).
		Render(truncateWidth(row.Value, valueMax))

	return label + badge
}

func truncateWidth(text string, width int) string {
	if width <= 0 || text == "" {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text
	}

	var b strings.Builder
	used := 0
	for _, r := range text {
		rw := lipgloss.Width(string(r))
		if used+rw > width {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String()
}
