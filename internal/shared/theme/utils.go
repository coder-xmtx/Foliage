package theme

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Appearance 是用户选择的外观模式，数值与 Segmented 下标一致：
// 0 = Light, 1 = Dark, 2 = System。
type Appearance int

const (
	AppearanceLight Appearance = iota
	AppearanceDark
	AppearanceSystem
)

func (a Appearance) Source() mygo.ThemeSource {
	switch a {
	case AppearanceLight:
		return mygo.ThemeLight
	case AppearanceDark:
		return mygo.ThemeDark
	default:
		return mygo.ThemeSystem
	}
}

// Apply 切换整个应用的外观（浅色 / 暗色 / 跟随系统）。
// 可在 App.Run 之前调用（启动时生效），也可在任意线程 / 事件处理器里调用。
func Apply(a Appearance) {
	mygo.Theme.SetSource(a.Source())
}

// Setup 让原生 UI 窗口使用 MD3 主题，并跟随 Apply 决定的明暗
// 每个窗口的 view 开头调用一次
func Setup(c *ui.Context) {
	c.SetThemes(lightUI, darkUI)
}
