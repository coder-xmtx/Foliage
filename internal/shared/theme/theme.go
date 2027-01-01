package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 包初始化时构建一次，之后作为不可变主题共享给所有窗口
var (
	lightUI = buildTheme(Light, false)
	darkUI  = buildTheme(Dark, true)
)

func buildTheme(md MD3Tokens, isDark bool) *ui.Theme {
	// 映射为 MyGo 内置主题
	base := ui.LightTheme()
	if isDark {
		base = ui.DarkTheme()
	}

	base.Dark = isDark

	// 窗口 / 控件表面
	base.Background = md.Background
	base.Surface = md.Surface2
	base.SurfaceHover = md.Surface3
	base.SurfacePressed = md.Surface4
	base.Border = md.OutlineVariant
	base.BorderStrong = md.Outline

	// 文字
	base.Text = md.OnSurface
	base.TextMuted = md.OnSurfaceVariant

	// 主色与状态层（MD3 状态层：OnPrimary 8% / 12% 叠在 Primary 上）
	base.Accent = md.Primary
	base.AccentHover = md.Primary.Mix(md.OnPrimary, 0.08)
	base.AccentPressed = md.Primary.Mix(md.OnPrimary, 0.12)
	base.AccentText = md.OnPrimary
	base.InactiveAccent = s.Color{} // 失焦不变色

	// 语义色
	base.Danger = md.Error
	base.Warning = md.Warning
	base.Success = md.Success

	// 选区 / 焦点环
	base.Selection = md.Primary.Alpha(0.24)
	base.Focus = md.Primary
	base.FocusRingWidth = 2
	base.FocusRingOffset = 2

	// 滚动条
	base.Scrollbar = md.OutlineVariant
	base.ScrollbarWidth = 8
	base.ScrollbarStyle = ui.ScrollbarStyle{
		Thumb:  md.OutlineVariant,
		Hover:  md.Outline,
		Active: md.OnSurfaceVariant,
	}

	// 反向表面 - 去除
	base.Inverse = s.Color{}
	base.InverseText = s.Color{}

	// 窗口内绘制菜单的选中行
	base.MenuHighlight = md.SecondaryContainer
	base.MenuHighlightText = md.OnSecondaryContainer

	// 形状 / 密度 / 禁用态
	base.Radius = 8
	base.Spacing = 4
	base.DisabledOpacity = 0.38 // MD3 disabled content ≈ 38%

	return base
}
