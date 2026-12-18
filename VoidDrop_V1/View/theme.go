package view

import "github.com/charmbracelet/lipgloss"

// Paleta única do terminal. Qualquer tela nova deve sair daqui.
const (
	HexOlive = "#666359"
	HexInk   = "#333025"
	HexKhaki = "#CCB66C"
	HexSun   = "#FFD854"
	HexGold  = "#FFC80D"
)

var (
	Olive = lipgloss.Color(HexOlive)
	Ink   = lipgloss.Color(HexInk)
	Khaki = lipgloss.Color(HexKhaki)
	Sun   = lipgloss.Color(HexSun)
	Gold  = lipgloss.Color(HexGold)
)

// Tone escolhe a borda do painel.
type Tone int

const (
	ToneAccent Tone = iota // ouro: confirmação e destaque
	ToneMuted              // oliva: informação secundária
	ToneAlert              // cáqui: algo que o usuário precisa corrigir
)

// Line é uma linha de painel. Com Badge, Value ganha o fundo de destaque.
type Line struct {
	Label string
	Value string
	Badge bool
}

// Scheme é o conjunto já ajustado ao fundo claro ou escuro do terminal.
type Scheme struct {
	Title, Body, Label, Hint lipgloss.TerminalColor
	BadgeFG, BadgeBG         lipgloss.TerminalColor
	Status                   lipgloss.TerminalColor
	Accent, Muted, Alert     lipgloss.TerminalColor
}

// CurrentScheme devolve as cores da paleta com contraste legível
// no fundo atual do terminal.
func CurrentScheme() Scheme {
	if lipgloss.HasDarkBackground() {
		return Scheme{
			Title:   Gold,
			Body:    Sun,
			Label:   Khaki,
			Hint:    Olive,
			BadgeFG: Gold,
			BadgeBG: Ink,
			Status:  Gold,
			Accent:  Gold,
			Muted:   Olive,
			Alert:   Khaki,
		}
	}

	return Scheme{
		Title:   Ink,
		Body:    Ink,
		Label:   Olive,
		Hint:    Olive,
		BadgeFG: Ink,
		BadgeBG: Gold,
		Status:  Ink,
		Accent:  Ink,
		Muted:   Olive,
		Alert:   Khaki,
	}
}

func (s Scheme) border(tone Tone) lipgloss.TerminalColor {
	switch tone {
	case ToneMuted:
		return s.Muted
	case ToneAlert:
		return s.Alert
	default:
		return s.Accent
	}
}
