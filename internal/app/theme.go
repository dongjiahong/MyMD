package app

import (
	"mymd/internal/editor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// chromePalette defines the minimalist Linear / Apple HIG neutral palette
// for the tab bar, sidebar, dividers, and modals (90%+ monochrome neutrals).
type chromePalette struct {
	dark bool

	windowBg     style.Color
	barBg        style.Color
	sidebarBg    style.Color
	paperBg      style.Color
	hairline     style.Color
	tabActiveBg  style.Color
	tabHoverBg   style.Color
	rowHoverBg   style.Color
	rowActiveBg  style.Color
	segTrackBg   style.Color
	segThumbBg   style.Color
	text         style.Color
	textMuted    style.Color
	textFaint    style.Color
	accent       style.Color
	dirtyDot     style.Color
	toastBg      style.Color
	toastBorder  style.Color
	toastText    style.Color
	modalScrim   style.Color
	modalBg      style.Color
	modalBorder  style.Color
}

func chromeColors(dark bool) chromePalette {
	if dark {
		return chromePalette{
			dark:        true,
			windowBg:    style.Hex("#141416"),
			barBg:       style.Hex("#141416"),
			sidebarBg:   style.Hex("#17171A"),
			paperBg:     style.Hex("#1B1C1F"),
			hairline:    style.RGBA(255, 255, 255, 0.08),
			tabActiveBg: style.Hex("#1B1C1F"),
			tabHoverBg:  style.RGBA(255, 255, 255, 0.05),
			rowHoverBg:  style.RGBA(255, 255, 255, 0.06),
			rowActiveBg: style.RGBA(255, 255, 255, 0.10),
			segTrackBg:  style.RGBA(255, 255, 255, 0.06),
			segThumbBg:  style.Hex("#27282D"),
			text:        style.Hex("#F4F4F5"),
			textMuted:   style.Hex("#A1A1AA"),
			textFaint:   style.Hex("#71717A"),
			accent:      style.Hex("#60A5FA"),
			dirtyDot:    style.Hex("#60A5FA"),
			toastBg:     style.Hex("#232429"),
			toastBorder: style.RGBA(255, 255, 255, 0.10),
			toastText:   style.Hex("#F4F4F5"),
			modalScrim:  style.RGBA(0, 0, 0, 0.56),
			modalBg:     style.Hex("#1D1E22"),
			modalBorder: style.RGBA(255, 255, 255, 0.10),
		}
	}
	return chromePalette{
		dark:        false,
		windowBg:    style.Hex("#F6F6F7"),
		barBg:       style.Hex("#F6F6F7"),
		sidebarBg:   style.Hex("#FAFAFB"),
		paperBg:     style.Hex("#FFFFFF"),
		hairline:    style.RGBA(0, 0, 0, 0.08),
		tabActiveBg: style.Hex("#FFFFFF"),
		tabHoverBg:  style.RGBA(0, 0, 0, 0.04),
		rowHoverBg:  style.RGBA(0, 0, 0, 0.045),
		rowActiveBg: style.RGBA(0, 0, 0, 0.075),
		segTrackBg:  style.RGBA(0, 0, 0, 0.05),
		segThumbBg:  style.Hex("#FFFFFF"),
		text:        style.Hex("#18181B"),
		textMuted:   style.Hex("#71717A"),
		textFaint:   style.Hex("#A1A1AA"),
		accent:      style.Hex("#2563EB"),
		dirtyDot:    style.Hex("#2563EB"),
		toastBg:     style.Hex("#18181B"),
		toastBorder: style.RGBA(0, 0, 0, 0.12),
		toastText:   style.Hex("#FAFAFA"),
		modalScrim:  style.RGBA(15, 23, 42, 0.28),
		modalBg:     style.Hex("#FFFFFF"),
		modalBorder: style.RGBA(0, 0, 0, 0.09),
	}
}

func documentTheme(dark bool) *ui.Theme {
	if dark {
		t := *ui.DarkTheme()
		t.Font = "system-ui"
		t.Background = style.Hex("#1B1C1F")
		t.Surface = style.Hex("#24252A")
		t.Text = style.Hex("#E4E4E7")
		t.TextMuted = style.Hex("#A1A1AA")
		t.Border = style.Hex("#32343A")
		t.Accent = style.Hex("#60A5FA")
		t.Selection = style.Hex("#60A5FA40")
		t.Focus = t.Accent.Alpha(0.55)
		return &t
	}
	t := *ui.LightTheme()
	t.Font = "system-ui"
	t.Background = style.Hex("#FFFFFF")
	t.Surface = style.Hex("#F4F4F5")
	t.Text = style.Hex("#18181B")
	t.TextMuted = style.Hex("#71717A")
	t.Border = style.Hex("#E4E4E7")
	t.Accent = style.Hex("#2563EB")
	t.Selection = style.Hex("#2563EB26")
	t.Focus = t.Accent.Alpha(0.55)
	return &t
}

func pageStyle(dark bool) editor.Page {
	if dark {
		return darkPageStyle()
	}
	return editor.Page{
		ImageShadow: style.Hex("#00000014"),
		MathBorder:  style.Hex("#E4E4E7"),
		MathShadow:  style.Hex("#0000001C"),
		Marker:      style.Hex("#2563EB"),
		Caption:     style.Hex("#71717A"),
		Placeholder: style.Hex("#A1A1AA"),
		TaskBorder:  style.Hex("#00000038"),
		TaskDone:    style.Hex("#71717AB3"),
		QuoteBar:    style.Hex("#D4D4D8"),
		Rule:        style.Hex("#18181B1F"),
		CodeFill:    style.Hex("#F8F9FA"),
		CodeBorder:  style.Hex("#E4E4E7"),
		CodeText:    style.Hex("#27272A"),
		CodeHover:   style.Hex("#2563EB"),
		CodeCard: editor.CodeCardStyle{
			Shadow:         style.Hex("#0F172A0A"),
			InnerRim:       style.Hex("#FFFFFFCC"),
			BorderHover:    style.Hex("#D4D4D8"),
			HeaderFill:     style.Hex("#F4F4F5"),
			HeaderDivider:  style.Hex("#E4E4E7"),
			HeaderInk:      style.Hex("#52525B"),
			HeaderMuted:    style.Hex("#71717A"),
			PillFill:       style.Hex("#18181B08"),
			PillHover:      style.Hex("#18181B12"),
			ActivePillFill: style.Hex("#2563EB18"),
			ActivePillInk:  style.Hex("#1D4ED8"),
			BadgeFill:      style.Hex("#18181B0C"),
			CopiedFill:     style.Hex("#16A34A17"),
			CopiedInk:      style.Hex("#15803D"),
			DotRest:        style.Hex("#D4D4D8"),
			DotClose:       style.Hex("#FF5F56"),
			DotMinimize:    style.Hex("#FFBD2E"),
			DotExpand:      style.Hex("#27C93F"),
			DotRim:         style.Hex("#00000014"),
			LineNumber:     style.Hex("#A1A1AA"),
			PreviewHover:   style.Hex("#18181B09"),
		},
		InlineFill:   style.Hex("#F4F4F5"),
		InlineText:   style.Hex("#27272A"),
		TableLine:    style.Hex("#E4E4E7"),
		TableHeader:  style.Hex("#F4F4F5"),
		Hover:        style.Hex("#18181B12"),
		TurnActive:   style.Hex("#E0EAFF"),
		BarFill:      style.Hex("#F4F4F5"),
		BarHover:     style.Hex("#E4E4E7"),
		BarSelected:  style.Hex("#BFDBFE"),
		CellSelected: style.Hex("#2563EB1A"),
		Danger:       style.Hex("#DC2626"),
		DangerCell:   style.Hex("#FEF2F2"),
		OnMarker:     style.Hex("#FFFFFF"),
		CellFills: map[string]style.Color{
			"light-gray": style.Hex("#F4F4F5E6"), "light-red": style.Hex("#FEF2F2"), "light-orange": style.Hex("#FFF7ED"),
			"light-yellow": style.Hex("#FEFCE8"), "light-green": style.Hex("#F0FDF4"), "light-blue": style.Hex("#EFF6FF"),
			"light-purple": style.Hex("#FAF5FF"), "medium-gray": style.Hex("#E4E4E7"), "gray": style.Hex("#F4F4F5"),
			"red": style.Hex("#FEE2E2"), "orange": style.Hex("#FFEDD5"), "yellow": style.Hex("#FEF9C3"), "green": style.Hex("#DCFCE7"),
			"blue": style.Hex("#DBEAFE"), "purple": style.Hex("#F3E8FF"),
		},
		FindMatch:   style.Hex("#FEF08ACC"),
		FindCurrent: style.Hex("#FB923C"),
		TextColors: map[string]style.Color{
			"gray": style.Hex("#71717A"), "red": style.Hex("#DC2626"), "orange": style.Hex("#EA580C"), "yellow": style.Hex("#CA8A04"),
			"green": style.Hex("#16A34A"), "blue": style.Hex("#2563EB"), "purple": style.Hex("#7C3AED"),
		},
		Highlights: map[string]style.Color{
			"light-gray": style.Hex("#F4F4F5"), "light-red": style.Hex("#FECACA"), "light-orange": style.Hex("#FED7AACC"),
			"light-yellow": style.Hex("#FEF08ACC"), "light-green": style.Hex("#BBF7D0CC"), "light-blue": style.Hex("#BFDBFEB3"),
			"light-purple": style.Hex("#DDD6FEB3"), "medium-gray": style.Hex("#E4E4E7CC"), "gray": style.Hex("#D4D4D8"),
			"red": style.Hex("#F87171"), "orange": style.Hex("#FB923C"), "yellow": style.Hex("#FACC15"), "green": style.Hex("#4ADE80"),
			"blue": style.Hex("#60A5FA8C"), "purple": style.Hex("#A78BFA8C"),
		},
		Popover: style.Hex("#FFFFFF"),
		Tints: map[string]style.Color{
			"blue": style.Hex("#2563EB"), "indigo": style.Hex("#4F46E5"), "green": style.Hex("#16A34A"),
			"orange": style.Hex("#EA580C"), "teal": style.Hex("#0D9488"), "yellow": style.Hex("#CA8A04"), "wathet": style.Hex("#0284C7"),
		},
		Tokens: editor.CodeTokens{
			Comment:   style.Hex("#848D97"),
			Keyword:   style.Hex("#CF222E"),
			String:    style.Hex("#0A6847"),
			Number:    style.Hex("#7C3AED"),
			Type:      style.Hex("#0550AE"),
			Function:  style.Hex("#8250DF"),
			Constant:  style.Hex("#B45309"),
			Decorator: style.Hex("#C026D3"),
			Operator:  style.Hex("#57606A"),
		},
		Callouts: map[string]editor.Callout{
			"":       {Fill: style.Hex("#EFF6FF"), Border: style.Hex("#BFDBFE"), Icon: style.Hex("#2563EB")},
			"green":  {Fill: style.Hex("#F0FDF4"), Border: style.Hex("#BBF7D0"), Icon: style.Hex("#16A34A")},
			"purple": {Fill: style.Hex("#FAF5FF"), Border: style.Hex("#DDD6FE"), Icon: style.Hex("#7C3AED")},
			"yellow": {Fill: style.Hex("#FFFBEB"), Border: style.Hex("#FDE68A"), Icon: style.Hex("#D97706")},
			"red":    {Fill: style.Hex("#FEF2F2"), Border: style.Hex("#FECACA"), Icon: style.Hex("#DC2626")},
		},
	}
}

func darkPageStyle() editor.Page {
	return editor.Page{
		ImageShadow: style.Hex("#00000028"),
		MathBorder:  style.Hex("#32343A"),
		MathShadow:  style.Hex("#00000059"),
		Marker:      style.Hex("#60A5FA"),
		Caption:     style.Hex("#A1A1AA"),
		Placeholder: style.Hex("#52525B"),
		TaskBorder:  style.Hex("#FFFFFF4D"),
		TaskDone:    style.Hex("#A1A1AA"),
		QuoteBar:    style.Hex("#52525B"),
		Rule:        style.Hex("#FFFFFF22"),
		CodeFill:    style.Hex("#141518"),
		CodeBorder:  style.Hex("#27282E"),
		CodeText:    style.Hex("#E4E4E7"),
		CodeHover:   style.Hex("#60A5FA"),
		CodeCard: editor.CodeCardStyle{
			Shadow:         style.Hex("#00000042"),
			InnerRim:       style.Hex("#FFFFFF0E"),
			BorderHover:    style.Hex("#3F3F46"),
			HeaderFill:     style.Hex("#191A1E"),
			HeaderDivider:  style.Hex("#27282E"),
			HeaderInk:      style.Hex("#D4D4D8"),
			HeaderMuted:    style.Hex("#71717A"),
			PillFill:       style.Hex("#FFFFFF0A"),
			PillHover:      style.Hex("#FFFFFF14"),
			ActivePillFill: style.Hex("#60A5FA26"),
			ActivePillInk:  style.Hex("#93C5FD"),
			BadgeFill:      style.Hex("#FFFFFF12"),
			CopiedFill:     style.Hex("#22C55E24"),
			CopiedInk:      style.Hex("#4ADE80"),
			DotRest:        style.Hex("#3F3F46"),
			DotClose:       style.Hex("#FF5F56"),
			DotMinimize:    style.Hex("#FFBD2E"),
			DotExpand:      style.Hex("#27C93F"),
			DotRim:         style.Hex("#FFFFFF1A"),
			LineNumber:     style.Hex("#52525B"),
			PreviewHover:   style.Hex("#FFFFFF09"),
		},
		InlineFill:   style.Hex("#27272A"),
		InlineText:   style.Hex("#E4E4E7"),
		TableLine:    style.Hex("#32343A"),
		TableHeader:  style.Hex("#222327"),
		Hover:        style.Hex("#FFFFFF14"),
		TurnActive:   style.Hex("#1E3A5F"),
		BarFill:      style.Hex("#27282D"),
		BarHover:     style.Hex("#35363D"),
		BarSelected:  style.Hex("#1D4ED8"),
		CellSelected: style.Hex("#60A5FA2E"),
		Danger:       style.Hex("#F87171"),
		DangerCell:   style.Hex("#451A1A"),
		OnMarker:     style.Hex("#FFFFFF"),
		CellFills: map[string]style.Color{
			"light-gray": style.Hex("#FFFFFF0D"), "light-red": style.Hex("#3B2527"), "light-orange": style.Hex("#3B2D21"),
			"light-yellow": style.Hex("#37341F"), "light-green": style.Hex("#22342A"), "light-blue": style.Hex("#222D44"),
			"light-purple": style.Hex("#2E2640"), "medium-gray": style.Hex("#FFFFFF14"), "gray": style.Hex("#FFFFFF1F"),
			"red": style.Hex("#572B2C"), "orange": style.Hex("#573D22"), "yellow": style.Hex("#545023"), "green": style.Hex("#264D2D"),
			"blue": style.Hex("#253D6B"), "purple": style.Hex("#3D2E63"),
		},
		FindMatch:   style.Hex("#FACC1555"),
		FindCurrent: style.Hex("#EA580C"),
		TextColors: map[string]style.Color{
			"gray": style.Hex("#A1A1AA"), "red": style.Hex("#F87171"), "orange": style.Hex("#FB923C"), "yellow": style.Hex("#FACC15"),
			"green": style.Hex("#4ADE80"), "blue": style.Hex("#60A5FA"), "purple": style.Hex("#C084FC"),
		},
		Highlights: map[string]style.Color{
			"light-gray": style.Hex("#FFFFFF1A"), "light-red": style.Hex("#F8717140"), "light-orange": style.Hex("#FB923C40"),
			"light-yellow": style.Hex("#FACC1540"), "light-green": style.Hex("#4ADE8040"), "light-blue": style.Hex("#60A5FA47"),
			"light-purple": style.Hex("#A78BFA47"), "medium-gray": style.Hex("#FFFFFF2E"), "gray": style.Hex("#FFFFFF47"),
			"red": style.Hex("#F8717180"), "orange": style.Hex("#FB923C80"), "yellow": style.Hex("#FACC1573"), "green": style.Hex("#4ADE8080"),
			"blue": style.Hex("#60A5FA80"), "purple": style.Hex("#A78BFA80"),
		},
		Popover: style.Hex("#232429"),
		Tints: map[string]style.Color{
			"blue": style.Hex("#60A5FA"), "indigo": style.Hex("#818CF8"), "green": style.Hex("#4ADE80"),
			"orange": style.Hex("#FB923C"), "teal": style.Hex("#2DD4BF"), "yellow": style.Hex("#FACC15"), "wathet": style.Hex("#38BDF8"),
		},
		Tokens: editor.CodeTokens{
			Comment:   style.Hex("#6E7681"),
			Keyword:   style.Hex("#FF7B72"),
			String:    style.Hex("#7EE787"),
			Number:    style.Hex("#D2A8FF"),
			Type:      style.Hex("#79C0FF"),
			Function:  style.Hex("#C084FC"),
			Constant:  style.Hex("#FFA657"),
			Decorator: style.Hex("#F472B6"),
			Operator:  style.Hex("#9CA3AF"),
		},
		Callouts: map[string]editor.Callout{
			"":       {Fill: style.Hex("#1E293B"), Border: style.Hex("#334155"), Icon: style.Hex("#60A5FA")},
			"green":  {Fill: style.Hex("#142E22"), Border: style.Hex("#1E4D37"), Icon: style.Hex("#4ADE80")},
			"purple": {Fill: style.Hex("#271E3D"), Border: style.Hex("#43316B"), Icon: style.Hex("#C084FC")},
			"yellow": {Fill: style.Hex("#332615"), Border: style.Hex("#5C411D"), Icon: style.Hex("#FBBF24")},
			"red":    {Fill: style.Hex("#351C1F"), Border: style.Hex("#5E2A30"), Icon: style.Hex("#F87171")},
		},
	}
}
