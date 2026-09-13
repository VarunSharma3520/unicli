package components

import tea "charm.land/bubbletea/v2"

type Header struct {
	Title    string
	Subtitle string
}

func NewHeader(title, subtitle string) Header {
	return Header{Title: title, Subtitle: subtitle}
}


func (m Header) View() tea.View {
	if m.Subtitle != "" {
		return tea.NewView(TitleStyle.Render(m.Title) + " " + SubtitleStyle.Render("— "+m.Subtitle))
	}
	return tea.NewView(TitleStyle.Render(m.Title))
}
