using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.Text.Json;

namespace VoiceWorkbench.Desktop;

public readonly record struct ArgbColor(byte A, byte R, byte G, byte B);

public readonly record struct ResolvedWindowTheme(bool Dark, byte R, byte G, byte B)
{
    // Win32 COLORREF 按 0x00BBGGRR 排列，供 DWM 标题栏底色属性使用。
    public int ColorRef => (B << 16) | (G << 8) | R;
}

public readonly record struct WindowThemePalette(
    ArgbColor WindowBackground,
    ArgbColor ChromeBackground,
    ArgbColor ChromeForeground,
    ArgbColor ChromeMutedForeground,
    ArgbColor ChromeHoverBackground,
    ArgbColor ChromePressedBackground,
    ArgbColor PopupBackground,
    ArgbColor PopupBorder,
    ArgbColor MenuHighlightBackground,
    ArgbColor DialogBackground,
    ArgbColor DialogButtonBackground,
    ArgbColor DialogPrimaryBackground,
    ArgbColor DialogPrimaryForeground);

// 窗口主题状态：与网页 window.theme 载荷一致，支持持久化和启动前恢复，避免深色主题启动闪白。
public sealed record WindowTheme(string Background, bool Dark, bool System, string? Theme = null)
{
    public const string PaperBackground = "#F7F7F7";
    public const string InkBackground = "#0F0F11";

    public static readonly WindowTheme Default = new(PaperBackground, false, true, "system");

    private static readonly JsonSerializerOptions JsonOptions = new() { PropertyNamingPolicy = JsonNamingPolicy.CamelCase };

    public static bool TryParseHex(string? hex, out byte r, out byte g, out byte b)
    {
        r = g = b = 0;
        if (string.IsNullOrEmpty(hex) || hex.Length != 7 || hex[0] != '#') return false;
        for (int i = 1; i < 7; i++)
        {
            if (!Uri.IsHexDigit(hex[i])) return false;
        }
        return byte.TryParse(hex.AsSpan(1, 2), NumberStyles.HexNumber, CultureInfo.InvariantCulture, out r)
            && byte.TryParse(hex.AsSpan(3, 2), NumberStyles.HexNumber, CultureInfo.InvariantCulture, out g)
            && byte.TryParse(hex.AsSpan(5, 2), NumberStyles.HexNumber, CultureInfo.InvariantCulture, out b);
    }

    public ResolvedWindowTheme Resolve(bool systemDark)
    {
        if (System) return systemDark ? new(true, 0x0F, 0x0F, 0x11) : new(false, 0xF7, 0xF7, 0xF7);
        if (TryParseHex(Background, out byte r, out byte g, out byte b)) return new(Dark, r, g, b);
        return Dark ? new(true, 0x0F, 0x0F, 0x11) : new(false, 0xF7, 0xF7, 0xF7);
    }

    public static WindowThemePalette BuildPalette(ResolvedWindowTheme resolved)
    {
        var background = new ArgbColor(0xFF, resolved.R, resolved.G, resolved.B);
        if (resolved.Dark)
        {
            // 深色浮层在页面底色上略微提亮，保持与夜墨、深海等不同深色主题的色相一致。
            var popup = new ArgbColor(
                0xFF,
                LiftChannel(resolved.R, 0.08),
                LiftChannel(resolved.G, 0.08),
                LiftChannel(resolved.B, 0.08));
            var foreground = new ArgbColor(0xFF, 0xED, 0xED, 0xEF);
            return new WindowThemePalette(
                WindowBackground: background,
                ChromeBackground: background,
                ChromeForeground: foreground,
                ChromeMutedForeground: new ArgbColor(0xFF, 0x8E, 0x8E, 0x94),
                ChromeHoverBackground: new ArgbColor(0x1A, 0xFF, 0xFF, 0xFF),
                ChromePressedBackground: new ArgbColor(0x28, 0xFF, 0xFF, 0xFF),
                PopupBackground: popup,
                PopupBorder: new ArgbColor(0x26, 0xFF, 0xFF, 0xFF),
                MenuHighlightBackground: new ArgbColor(0x1F, 0xFF, 0xFF, 0xFF),
                DialogBackground: popup,
                DialogButtonBackground: new ArgbColor(0x1F, 0xFF, 0xFF, 0xFF),
                DialogPrimaryBackground: foreground,
                DialogPrimaryForeground: background);
        }

        var lightForeground = new ArgbColor(0xFF, 0x18, 0x18, 0x1A);
        var white = new ArgbColor(0xFF, 0xFF, 0xFF, 0xFF);
        return new WindowThemePalette(
            WindowBackground: background,
            ChromeBackground: background,
            ChromeForeground: lightForeground,
            ChromeMutedForeground: new ArgbColor(0xFF, 0x6B, 0x6B, 0x6E),
            ChromeHoverBackground: new ArgbColor(0x12, 0x00, 0x00, 0x00),
            ChromePressedBackground: new ArgbColor(0x1E, 0x00, 0x00, 0x00),
            PopupBackground: white,
            PopupBorder: new ArgbColor(0x1F, 0x00, 0x00, 0x00),
            MenuHighlightBackground: new ArgbColor(0x12, 0x00, 0x00, 0x00),
            DialogBackground: white,
            DialogButtonBackground: new ArgbColor(0xFF, 0xEF, 0xEF, 0xEF),
            DialogPrimaryBackground: lightForeground,
            DialogPrimaryForeground: white);
    }

    private static byte LiftChannel(byte channel, double amount)
        => (byte)Math.Clamp((int)Math.Round(channel + (255 - channel) * amount), 0, 255);

    public static WindowTheme Load(string path)
    {
        try
        {
            var saved = JsonSerializer.Deserialize<WindowTheme>(File.ReadAllText(path), JsonOptions);
            if (saved is null) return Default;
            if (!saved.System && !TryParseHex(saved.Background, out _, out _, out _)) return Default;
            return saved;
        }
        catch (Exception error) when (error is IOException or UnauthorizedAccessException or JsonException)
        {
            Debug.WriteLine($"未读取窗口主题，使用默认主题：{error.Message}");
            return Default;
        }
    }

    public void Save(string path)
    {
        try
        {
            if (Path.GetDirectoryName(path) is { Length: > 0 } directory) Directory.CreateDirectory(directory);
            File.WriteAllText(path + ".tmp", JsonSerializer.Serialize(this, JsonOptions));
            File.Move(path + ".tmp", path, true);
        }
        catch (Exception error) when (error is IOException or UnauthorizedAccessException)
        {
            Debug.WriteLine($"未保存窗口主题：{error.Message}");
        }
    }
}
