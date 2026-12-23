using System;
using System.Collections.Generic;
using System.Drawing;
using System.Runtime.InteropServices;
using System.Windows.Forms;

// Interactive, opt-in WM_TOUCH receiver. It never injects input or changes the display layout.
public sealed class TouchPanel : Form
{
    [DllImport("user32.dll")] static extern bool RegisterTouchWindow(IntPtr h, uint flags);
    [DllImport("user32.dll")] static extern IntPtr SetThreadDpiAwarenessContext(IntPtr h);
    [DllImport("user32.dll")] static extern bool CloseTouchInputHandle(IntPtr h);
    [DllImport("user32.dll")] static extern bool GetTouchInputInfo(IntPtr h, uint count, [Out] Touch[] points, int size);
    [StructLayout(LayoutKind.Sequential)]
    struct Touch {
        public int x, y;
        public IntPtr device;
        public uint id, flags, mask, time;
        public UIntPtr extra;
        public uint width, height;
    }

    readonly Dictionary<uint, Point> fingers = new Dictionary<uint, Point>();
    int peak;
    int spread;
    int frames;
    public static void Open(string name, int seconds)
    {
        SetThreadDpiAwarenessContext(new IntPtr(-4));
        foreach (var s in Screen.AllScreens)
        {
            if (s.DeviceName != name || s.Primary) continue;
            using var form = new TouchPanel();
            form.Text = "Yoripane · Windows touch";
            form.StartPosition = FormStartPosition.Manual;
            var area = s.Bounds;
            area.Inflate(-70, -70);
            form.Bounds = area;
            form.BackColor = Color.FromArgb(13,48,48);
            form.DoubleBuffered = true;
            form.Shown += (a,b) => {
                if (!RegisterTouchWindow(form.Handle, 0)) {
                    Console.WriteLine("WM_TOUCH unavailable");
                    form.Close();
                }
            };
            using var timer = new System.Windows.Forms.Timer();
            timer.Interval = 500;
            var deadline = DateTime.UtcNow.AddSeconds(seconds);
            timer.Tick += (a,b) => {
                if (DateTime.UtcNow >= deadline || Screen.FromControl(form).DeviceName != name) form.Close();
            };
            timer.Start();
            Application.Run(form);
            Console.WriteLine("Peak contacts: "+form.peak+"   Frames: "+form.frames);
            return;
        }
        throw new InvalidOperationException("Test target is unavailable");
    }

    protected override void WndProc(ref Message m)
    {
        if (m.Msg != 0x240) { base.WndProc(ref m); return; }
        uint n = (uint)(m.WParam.ToInt64() & 65535);
        try {
            Touch[] points = new Touch[n];
            if (GetTouchInputInfo(m.LParam,n,points,Marshal.SizeOf(typeof(Touch)))) {
                frames++;
                foreach (var point in points) {
                    if ((point.flags & 4) != 0) fingers.Remove(point.id);
                    else fingers[point.id] = PointToClient(new Point(point.x/100, point.y/100));
                }
                if (peak < fingers.Count) {
                    peak = fingers.Count;
                    Console.WriteLine("WM_TOUCH contacts: "+peak);
                }
                Invalidate();
            }
        } finally { CloseTouchInputHandle(m.LParam); }
        m.Result = IntPtr.Zero;
    }

    protected override void OnPaint(PaintEventArgs e)
    {
        base.OnPaint(e);
        var g = e.Graphics;
        using var title = new Font("Segoe UI",32,FontStyle.Bold);
        using var body = new Font("Yu Gothic UI",23);
        using var pen = new Pen(Color.Aquamarine,5);
        g.DrawString("Yoripane    /    Windows touch",title,Brushes.White,45,35);
        g.DrawString("中央で 2 本の指を広げたり、閉じたりしてください",body,Brushes.White,49,118);
        var p = new List<Point>(fingers.Values);
        if (p.Count >= 2) {
            g.DrawLine(pen,p[0],p[1]);
            spread = (int)Math.Sqrt(Math.Pow(p[0].X-p[1].X,2)+Math.Pow(p[0].Y-p[1].Y,2));
        }
        foreach (var x in p) {
            g.DrawEllipse(pen,x.X-58,x.Y-58,116,116);
            g.FillEllipse(Brushes.Aquamarine,x.X-23,x.Y-23,46,46);
        }
        g.DrawString("Active   "+fingers.Count+"       Peak   "+peak+"       Distance   "+spread+" px",title,Brushes.Aquamarine,45,Height-160);
    }
}
