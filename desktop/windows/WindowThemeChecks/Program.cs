using VoiceWorkbench.Desktop;

static void Require(bool condition, string message)
{
    if (!condition) throw new Exception(message);
}

Require(WindowTheme.TryParseHex("#0F0F11", out byte r, out byte g, out byte b) && r == 0x0F && g == 0x0F && b == 0x11, "应解析夜墨底色。");
Require(WindowTheme.TryParseHex("#04181a", out r, out g, out b) && r == 0x04 && g == 0x18 && b == 0x1A, "应支持小写十六进制。");
foreach (string? invalid in new[] { null, "", "#FFF", "0F0F11", "#GGGGGG", "#0F0F1100", "# 0F0F1" })
{
    Require(!WindowTheme.TryParseHex(invalid, out _, out _, out _), $"非法色值不应通过校验：{invalid}");
}

// 跟随系统：浅色用纸白，深色用夜墨。
var systemLight = WindowTheme.Default.Resolve(systemDark: false);
Require(!systemLight.Dark && systemLight.R == 0xF7 && systemLight.G == 0xF7 && systemLight.B == 0xF7, "跟随系统浅色应为纸白。");
var systemDark = WindowTheme.Default.Resolve(systemDark: true);
Require(systemDark.Dark && systemDark.R == 0x0F && systemDark.G == 0x0F && systemDark.B == 0x11, "跟随系统深色应为夜墨。");

// 显式深色主题（夜墨、深海）与 COLORREF 字节序（0x00BBGGRR）。
var ink = new WindowTheme("#0F0F11", Dark: true, System: false).Resolve(systemDark: false);
Require(ink.Dark && ink.R == 0x0F && ink.G == 0x0F && ink.B == 0x11 && ink.ColorRef == 0x00110F0F, "显式夜墨不应被浅色系统覆盖。");
var abyss = new WindowTheme("#04181A", Dark: true, System: false).Resolve(systemDark: false);
Require(abyss.Dark && abyss.ColorRef == 0x001A1804, "深海 COLORREF 应为 BBGGRR。");

// 显式浅色主题（宣纸）不受深色系统影响。
var sand = new WindowTheme("#F3EEE4", Dark: false, System: false).Resolve(systemDark: true);
Require(!sand.Dark && sand.R == 0xF3 && sand.G == 0xEE && sand.B == 0xE4, "显式宣纸不应被深色系统覆盖。");

// 调色板对比度与浮层亮度。
var darkPalette = WindowTheme.BuildPalette(ink);
Require(darkPalette.ChromeBackground == new ArgbColor(0xFF, 0x0F, 0x0F, 0x11), "夜墨标题栏底色应与页面底色一致。");
Require(darkPalette.ChromeForeground.R > 0xD0 && darkPalette.ChromeForeground.G > 0xD0 && darkPalette.ChromeForeground.B > 0xD0, "深色标题栏前景应为浅色。");
Require(darkPalette.PopupBackground.R > darkPalette.ChromeBackground.R, "深色菜单浮层应略高于标题栏底色。");

var lightPalette = WindowTheme.BuildPalette(systemLight);
Require(lightPalette.ChromeBackground == new ArgbColor(0xFF, 0xF7, 0xF7, 0xF7), "纸白标题栏底色应与页面底色一致。");
Require(lightPalette.ChromeForeground.R < 0x30 && lightPalette.ChromeForeground.G < 0x30 && lightPalette.ChromeForeground.B < 0x30, "浅色标题栏前景应为深色。");
Require(lightPalette.PopupBackground == new ArgbColor(0xFF, 0xFF, 0xFF, 0xFF), "浅色菜单浮层应为白色。");

// 持久化与损坏文件降级。
string directory = Path.Combine(Path.GetTempPath(), "yovoice-theme-check-" + Guid.NewGuid().ToString("N"));
string path = Path.Combine(directory, "window-theme.json");
try
{
    Require(WindowTheme.Load(path) == WindowTheme.Default, "首次启动应默认跟随系统。");
    var savedInk = new WindowTheme("#0F0F11", Dark: true, System: false, Theme: "ink");
    savedInk.Save(path);
    Require(WindowTheme.Load(path) == savedInk, "主题应能保存并原样恢复。");
    foreach (string broken in new[] { "{broken", "{}", "{\"background\":\"bad\",\"dark\":true,\"system\":false}" })
    {
        File.WriteAllText(path, broken);
        Require(WindowTheme.Load(path) == WindowTheme.Default, "损坏的主题文件不应阻止启动。");
    }
}
finally { if (Directory.Exists(directory)) Directory.Delete(directory, true); }

Console.WriteLine("窗口主题解析、调色板映射及持久化检查通过。");
