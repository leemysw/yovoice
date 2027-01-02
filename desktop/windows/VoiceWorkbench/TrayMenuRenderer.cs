using System.Drawing;
using System.Drawing.Drawing2D;
using System.Runtime.InteropServices;
using Forms = System.Windows.Forms;

namespace VoiceWorkbench.Desktop;

// 托盘右键菜单：WinForms 默认是经典 Windows 样式的灰底菜单，这里按应用主题重绘底色、描边、悬停与文字，
// 并请求系统圆角；高对比度模式交回系统绘制。
internal sealed class TrayMenuRenderer : Forms.ToolStripRenderer
{
    // Windows 11（22000）起 DWM 支持菜单圆角与边框色，之前的系统由这里画方角描边。
    private static readonly bool RoundedBySystem = Environment.OSVersion.Version.Build >= 22000;
    private WindowThemePalette? palette;
    private Forms.ContextMenuStrip? menu;

    public void Attach(Forms.ContextMenuStrip target)
    {
        menu = target;
        target.ShowImageMargin = false;
        target.ShowCheckMargin = false;
        target.Padding = new Forms.Padding(4);
        target.Font = new Font("Segoe UI", 9.75f);
        target.MinimumSize = new Size(180, 0);
        foreach (Forms.ToolStripItem item in target.Items)
        {
            if (item is Forms.ToolStripSeparator) continue;
            item.Padding = new Forms.Padding(6, 5, 6, 5);
        }
        target.HandleCreated += (_, _) => ApplyWindowAttributes();
        target.Opening += (_, _) => ApplyWindowAttributes();
        Refresh();
    }

    public void Apply(WindowThemePalette? next)
    {
        palette = next;
        Refresh();
    }

    private void Refresh()
    {
        if (menu is null) return;
        if (palette is null) menu.Renderer = new Forms.ToolStripSystemRenderer();
        else menu.Renderer = this;
        ApplyWindowAttributes();
        menu.Invalidate();
    }

    private void ApplyWindowAttributes()
    {
        if (menu is null || !menu.IsHandleCreated || palette is not { } colors || !RoundedBySystem) return;
        const int windowCornerPreference = 33, borderColor = 34;
        int roundSmall = 3;
        var border = Over(colors.PopupBorder, colors.PopupBackground);
        int colorRef = (border.B << 16) | (border.G << 8) | border.R;
        _ = DwmSetWindowAttribute(menu.Handle, windowCornerPreference, ref roundSmall, sizeof(int));
        _ = DwmSetWindowAttribute(menu.Handle, borderColor, ref colorRef, sizeof(int));
    }

    protected override void OnRenderToolStripBackground(Forms.ToolStripRenderEventArgs e)
    {
        if (palette is not { } colors) return;
        using var brush = new SolidBrush(ToColor(colors.PopupBackground));
        e.Graphics.FillRectangle(brush, e.AffectedBounds);
    }

    protected override void OnRenderToolStripBorder(Forms.ToolStripRenderEventArgs e)
    {
        // 系统已画圆角边框时不再叠一层方角线。
        if (palette is not { } colors || RoundedBySystem) return;
        using var pen = new Pen(Over(colors.PopupBorder, colors.PopupBackground));
        e.Graphics.DrawRectangle(pen, 0, 0, e.ToolStrip.Width - 1, e.ToolStrip.Height - 1);
    }

    protected override void OnRenderMenuItemBackground(Forms.ToolStripItemRenderEventArgs e)
    {
        if (palette is not { } colors || !e.Item.Selected || !e.Item.Enabled) return;
        var bounds = new Rectangle(Point.Empty, e.Item.Size);
        bounds.Inflate(-2, -1);
        float radius = 6 * e.Graphics.DpiX / 96f;
        using var path = RoundedRectangle(bounds, radius);
        using var brush = new SolidBrush(Over(colors.MenuHighlightBackground, colors.PopupBackground));
        e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
        e.Graphics.FillPath(brush, path);
    }

    protected override void OnRenderItemText(Forms.ToolStripItemTextRenderEventArgs e)
    {
        if (palette is { } colors) e.TextColor = ToColor(e.Item.Enabled ? colors.ChromeForeground : colors.ChromeMutedForeground);
        base.OnRenderItemText(e);
    }

    protected override void OnRenderSeparator(Forms.ToolStripSeparatorRenderEventArgs e)
    {
        if (palette is not { } colors) return;
        int y = e.Item.Height / 2;
        using var pen = new Pen(Over(colors.PopupBorder, colors.PopupBackground));
        e.Graphics.DrawLine(pen, 8, y, e.Item.Width - 8, y);
    }

    private static GraphicsPath RoundedRectangle(Rectangle bounds, float radius)
    {
        float diameter = Math.Min(radius * 2, Math.Min(bounds.Width, bounds.Height));
        var path = new GraphicsPath();
        path.AddArc(bounds.Left, bounds.Top, diameter, diameter, 180, 90);
        path.AddArc(bounds.Right - diameter, bounds.Top, diameter, diameter, 270, 90);
        path.AddArc(bounds.Right - diameter, bounds.Bottom - diameter, diameter, diameter, 0, 90);
        path.AddArc(bounds.Left, bounds.Bottom - diameter, diameter, diameter, 90, 90);
        path.CloseFigure();
        return path;
    }

    private static Color ToColor(ArgbColor color) => Color.FromArgb(color.A, color.R, color.G, color.B);

    // 主题里的悬停与描边是半透明色，先按浮层底色混合成不透明色再交给 GDI 绘制。
    private static Color Over(ArgbColor top, ArgbColor bottom)
    {
        double alpha = top.A / 255.0;
        int Mix(byte front, byte back) => (int)Math.Round(front * alpha + back * (1 - alpha));
        return Color.FromArgb(0xFF, Mix(top.R, bottom.R), Mix(top.G, bottom.G), Mix(top.B, bottom.B));
    }

    [DllImport("dwmapi.dll")]
    private static extern int DwmSetWindowAttribute(IntPtr handle, int attribute, ref int value, int size);
}
