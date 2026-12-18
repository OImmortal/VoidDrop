// Package view desenha o terminal do VoidDrop.
//
// Cores em theme.go. Painéis, dica e status em ui.go.
// As funções Recive* preservam o fluxo que o serviço já chama.
package view

import (
	models "VoidDrop_V1/Models"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var logo = `
██╗   ██╗ ██████╗ ██╗██████╗ ██████╗ ██████╗  ██████╗ ██████╗ 
██║   ██║██╔═══██╗██║██╔══██╗██╔══██╗██╔══██╗██╔═══██╗██╔══██╗
██║   ██║██║   ██║██║██║  ██║██║  ██║██████╔╝██║   ██║██████╔╝
╚██╗ ██╔╝██║   ██║██║██║  ██║██║  ██║██╔══██╗██║   ██║██╔═══╝ 
 ╚████╔╝ ╚██████╔╝██║██████╔╝██████╔╝██║  ██║╚██████╔╝██║     
  ╚═══╝   ╚═════╝ ╚═╝╚═════╝ ╚═════╝ ╚═╝  ╚═╝ ╚═════╝ ╚═╝     
`

func ShowLogo() {
	uiMu.Lock()
	defer uiMu.Unlock()
	fmt.Print(renderLogo(terminalSize()))
}

func renderLogo(columns int) string {
	scheme := CurrentScheme()
	art := logoArt()
	styled := lipgloss.NewStyle().Foreground(scheme.Title).Bold(true).Render(art)

	artWidth := 0
	for _, line := range strings.Split(styled, "\n") {
		if width := lipgloss.Width(line); width > artWidth {
			artWidth = width
		}
	}

	var b strings.Builder
	if columns >= artWidth && artWidth > 0 {
		b.WriteString(styled)
	} else {
		b.WriteString(lipgloss.NewStyle().Foreground(scheme.Title).Bold(true).Render("VOIDDROP"))
	}
	b.WriteByte('\n')
	b.WriteString(lipgloss.NewStyle().Foreground(scheme.Label).Render("transferência ponto a ponto"))
	b.WriteByte('\n')
	return b.String()
}

func logoArt() string {
	lines := strings.Split(strings.Trim(logo, "\n"), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

func ClearTerminal() {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}

	cmd.Stdout = os.Stdout
	_ = cmd.Run()
}

func ReciveCreateAction(response models.Request) {
	rows := []Line{
		{Value: "Passe esse código para quem vai receber o arquivo."},
	}
	if response.Room == "" {
		rows = append([]Line{{Value: "O servidor ainda não devolveu o código da sala."}}, rows...)
	} else {
		rows = append([]Line{{Label: "Código", Value: response.Room, Badge: true}}, rows...)
	}

	Show(ToneAccent, "Sala criada", rows...)
	Hint("Enter encerra a sessão.")
	StartStatus("Aguardando o outro participante entrar na sala")
}

func ReciveJoinAction(response models.Request, typeUser int) {
	_ = response
	_ = typeUser

	StopStatus()
	ClearTerminal()
	ShowLogo()

	Show(ToneAccent, "Sala encontrada",
		Line{Value: "Os dois lados já estão na mesma sala."},
		Line{Value: "A ligação direta entre as máquinas começa agora."},
	)
	Hint("Enter encerra a sessão.")
	StartStatus("Estabelecendo a ligação direta entre as máquinas")
}

// ShowLinkState traduz o estado WebRTC para o painel. Estados intermediários
// só atualizam a linha de espera.
func ShowLinkState(state string) {
	switch state {
	case "connecting":
		StartStatus("Negociando a rota direta entre as máquinas")
	case "connected":
		Show(ToneAccent, "Ligação direta",
			Line{Value: "As duas máquinas estão conectadas ponto a ponto."},
		)
	case "failed":
		Show(ToneAlert, "Conexão falhou",
			Line{Value: "Não foi possível manter a ligação entre as máquinas."},
		)
	case "closed":
		Show(ToneAlert, "Conexão encerrada",
			Line{Value: "A ligação entre as máquinas foi encerrada."},
		)
	}
}
