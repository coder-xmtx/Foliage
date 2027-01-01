package theme

import s "github.com/egoist/mygo/style"

// MD3 语义颜色结构体
type MD3Tokens struct {
	// Primary
	Primary            s.Color
	OnPrimary          s.Color
	PrimaryContainer   s.Color
	OnPrimaryContainer s.Color

	// Secondary
	Secondary            s.Color
	OnSecondary          s.Color
	SecondaryContainer   s.Color
	OnSecondaryContainer s.Color

	// Tertiary
	Tertiary            s.Color
	OnTertiary          s.Color
	TertiaryContainer   s.Color
	OnTertiaryContainer s.Color

	// Error
	Error            s.Color
	OnError          s.Color
	ErrorContainer   s.Color
	OnErrorContainer s.Color

	// Success（扩展）
	Success            s.Color
	OnSuccess          s.Color
	SuccessContainer   s.Color
	OnSuccessContainer s.Color

	// Warning（扩展）
	Warning            s.Color
	OnWarning          s.Color
	WarningContainer   s.Color
	OnWarningContainer s.Color

	// Background
	Background   s.Color
	OnBackground s.Color

	// Surface
	Surface          s.Color
	OnSurface        s.Color
	SurfaceVariant   s.Color
	OnSurfaceVariant s.Color

	// Outline
	Outline        s.Color
	OutlineVariant s.Color

	// Shadow and Scrim
	Shadow s.Color
	Scrim  s.Color

	// Surface 0~5
	Surface0 s.Color
	Surface1 s.Color
	Surface2 s.Color
	Surface3 s.Color
	Surface4 s.Color
	Surface5 s.Color
}

// 色版 - 浅色
var Light = MD3Tokens{
	// Primary
	Primary:            s.Hex("#006d40"),
	OnPrimary:          s.Hex("#ffffff"),
	PrimaryContainer:   s.Hex("#95f7b9"),
	OnPrimaryContainer: s.Hex("#002110"),

	// Secondary
	Secondary:            s.Hex("#4f6354"),
	OnSecondary:          s.Hex("#ffffff"),
	SecondaryContainer:   s.Hex("#d1e8d5"),
	OnSecondaryContainer: s.Hex("#0c1f14"),

	// Tertiary
	Tertiary:            s.Hex("#3b6470"),
	OnTertiary:          s.Hex("#ffffff"),
	TertiaryContainer:   s.Hex("#bee9f8"),
	OnTertiaryContainer: s.Hex("#001f27"),

	// Error
	Error:            s.Hex("#ba1a1a"),
	OnError:          s.Hex("#ffffff"),
	ErrorContainer:   s.Hex("#ffdad6"),
	OnErrorContainer: s.Hex("#410002"),

	// Success（扩展）
	Success:            s.Hex("#2f6b3a"),
	OnSuccess:          s.Hex("#ffffff"),
	SuccessContainer:   s.Hex("#b0f1be"),
	OnSuccessContainer: s.Hex("#00210a"),

	// Warning（扩展）
	Warning:            s.Hex("#7a5900"),
	OnWarning:          s.Hex("#ffffff"),
	WarningContainer:   s.Hex("#ffdf9e"),
	OnWarningContainer: s.Hex("#261a00"),

	// Background
	Background:   s.Hex("#fbfdf8"),
	OnBackground: s.Hex("#191c1a"),

	// Surface
	Surface:          s.Hex("#fbfdf8"),
	OnSurface:        s.Hex("#191c1a"),
	SurfaceVariant:   s.Hex("#dce5db"),
	OnSurfaceVariant: s.Hex("#414942"),

	// Outline
	Outline:        s.Hex("#717971"),
	OutlineVariant: s.Hex("#c0c9c0"),

	// Shadow
	Shadow: s.Hex("#000000"),
	Scrim:  s.Hex("#000000"),

	// Surface 0~5
	Surface0: s.Hex("#fbfdf8"),
	Surface1: s.Hex("#eff6ef"),
	Surface2: s.Hex("#e7f2ea"),
	Surface3: s.Hex("#dfede4"),
	Surface4: s.Hex("#ddece2"),
	Surface5: s.Hex("#d9e9df"),
}

// 色版 - 深色
var Dark = MD3Tokens{
	// Primary
	Primary:            s.Hex("#79da9f"),
	OnPrimary:          s.Hex("#00391f"),
	PrimaryContainer:   s.Hex("#00522f"),
	OnPrimaryContainer: s.Hex("#95f7b9"),

	// Secondary
	Secondary:            s.Hex("#b5ccba"),
	OnSecondary:          s.Hex("#213528"),
	SecondaryContainer:   s.Hex("#374b3d"),
	OnSecondaryContainer: s.Hex("#d1e8d5"),

	// Tertiary
	Tertiary:            s.Hex("#a3cddb"),
	OnTertiary:          s.Hex("#033641"),
	TertiaryContainer:   s.Hex("#214c58"),
	OnTertiaryContainer: s.Hex("#bee9f8"),

	// Error
	Error:            s.Hex("#ffb4ab"),
	OnError:          s.Hex("#690005"),
	ErrorContainer:   s.Hex("#93000a"),
	OnErrorContainer: s.Hex("#ffb4ab"),

	// Success（扩展）
	Success:            s.Hex("#98d59d"),
	OnSuccess:          s.Hex("#00391f"),
	SuccessContainer:   s.Hex("#17512b"),
	OnSuccessContainer: s.Hex("#b2f0bd"),

	// Warning（扩展）
	Warning:            s.Hex("#f0c24a"),
	OnWarning:          s.Hex("#3f2e00"),
	WarningContainer:   s.Hex("#5c4500"),
	OnWarningContainer: s.Hex("#ffdf9e"),

	// Background
	Background:   s.Hex("#191c1a"),
	OnBackground: s.Hex("#e1e3de"),

	// Surface
	Surface:          s.Hex("#191c1a"),
	OnSurface:        s.Hex("#e1e3de"),
	SurfaceVariant:   s.Hex("#414942"),
	OnSurfaceVariant: s.Hex("#c0c9c0"),

	// Outline
	Outline:        s.Hex("#8a938b"),
	OutlineVariant: s.Hex("#414942"),

	// Shadow
	Shadow: s.Hex("#000000"),
	Scrim:  s.Hex("#000000"),

	// Surface 0~5
	Surface0: s.Hex("#191c1a"),
	Surface1: s.Hex("#1e2520"),
	Surface2: s.Hex("#212b24"),
	Surface3: s.Hex("#243129"),
	Surface4: s.Hex("#24322a"),
	Surface5: s.Hex("#26362c"),
}

// 色板 - 深浅切换
var Palette = MD3Tokens{
	// Primary
	Primary:            s.LightDark(Light.Primary, Dark.Primary),
	OnPrimary:          s.LightDark(Light.OnPrimary, Dark.OnPrimary),
	PrimaryContainer:   s.LightDark(Light.PrimaryContainer, Dark.PrimaryContainer),
	OnPrimaryContainer: s.LightDark(Light.OnPrimaryContainer, Dark.OnPrimaryContainer),

	// Secondary
	Secondary:            s.LightDark(Light.Secondary, Dark.Secondary),
	OnSecondary:          s.LightDark(Light.OnSecondary, Dark.OnSecondary),
	SecondaryContainer:   s.LightDark(Light.SecondaryContainer, Dark.SecondaryContainer),
	OnSecondaryContainer: s.LightDark(Light.OnSecondaryContainer, Dark.OnSecondaryContainer),

	// Tertiary
	Tertiary:            s.LightDark(Light.Tertiary, Dark.Tertiary),
	OnTertiary:          s.LightDark(Light.OnTertiary, Dark.OnTertiary),
	TertiaryContainer:   s.LightDark(Light.TertiaryContainer, Dark.TertiaryContainer),
	OnTertiaryContainer: s.LightDark(Light.OnTertiaryContainer, Dark.OnTertiaryContainer),

	// Error
	Error:            s.LightDark(Light.Error, Dark.Error),
	OnError:          s.LightDark(Light.OnError, Dark.OnError),
	ErrorContainer:   s.LightDark(Light.ErrorContainer, Dark.ErrorContainer),
	OnErrorContainer: s.LightDark(Light.OnErrorContainer, Dark.OnErrorContainer),

	// Success（扩展）
	Success:            s.LightDark(Light.Success, Dark.Success),
	OnSuccess:          s.LightDark(Light.OnSuccess, Dark.OnSuccess),
	SuccessContainer:   s.LightDark(Light.SuccessContainer, Dark.SuccessContainer),
	OnSuccessContainer: s.LightDark(Light.OnSuccessContainer, Dark.OnSuccessContainer),

	// Warning（扩展）
	Warning:            s.LightDark(Light.Warning, Dark.Warning),
	OnWarning:          s.LightDark(Light.OnWarning, Dark.OnWarning),
	WarningContainer:   s.LightDark(Light.WarningContainer, Dark.WarningContainer),
	OnWarningContainer: s.LightDark(Light.OnWarningContainer, Dark.OnWarningContainer),

	// Background
	Background:   s.LightDark(Light.Background, Dark.Background),
	OnBackground: s.LightDark(Light.OnBackground, Dark.OnBackground),

	// Surface
	Surface:   s.LightDark(Light.Surface, Dark.Surface),
	OnSurface: s.LightDark(Light.OnSurface, Dark.OnSurface),

	// Outline
	Outline:          s.LightDark(Light.Outline, Dark.Outline),
	OutlineVariant:   s.LightDark(Light.OutlineVariant, Dark.OutlineVariant),
	SurfaceVariant:   s.LightDark(Light.SurfaceVariant, Dark.SurfaceVariant),
	OnSurfaceVariant: s.LightDark(Light.OnSurfaceVariant, Dark.OnSurfaceVariant),

	// Shadow
	Shadow: s.LightDark(Light.Shadow, Dark.Shadow),
	Scrim:  s.LightDark(Light.Scrim, Dark.Scrim),

	// Surface 0~5
	Surface0: s.LightDark(Light.Surface0, Dark.Surface0),
	Surface1: s.LightDark(Light.Surface1, Dark.Surface1),
	Surface2: s.LightDark(Light.Surface2, Dark.Surface2),
	Surface3: s.LightDark(Light.Surface3, Dark.Surface3),
	Surface4: s.LightDark(Light.Surface4, Dark.Surface4),
	Surface5: s.LightDark(Light.Surface5, Dark.Surface5),
}
