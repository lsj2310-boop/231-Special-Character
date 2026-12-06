//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const appName = "231 특수문자"
const windowTitle = appName + " - Made by LEE SAGN IL"
const className = "231SpecialCharacterWindow_v1"
const wmTray = 0x8001
const wmShow = 0x8002

type POINT struct{ X, Y int32 }
type RECT struct{ L, T, R, B int32 }
type MSG struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             POINT
	Private        uint32
}
type WNDCLASSEX struct {
	Size, Style                        uint32
	WndProc                            uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	SmallIcon                          uintptr
}
type PAINTSTRUCT struct {
	DC                 uintptr
	Erase              int32
	Paint              RECT
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type TRACKMOUSEEVENT struct {
	Size, Flags uint32
	Hwnd        uintptr
	HoverTime   uint32
}
type NOTIFYICONDATA struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Timeout             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	BalloonIcon         uintptr
}

type group struct {
	name  string
	chars []rune
}
type cell struct {
	rect RECT
	ch   rune
}

var groups = []group{
	{"기호문자", unique("·‥…¨〃‐―∥＼∼´～ˇ˘˝˚˙¸˛¡¿ː＇＂※§¶†‡ªº¹²³⁴⁵⁶⁷⁸⁹⁰" + "±×÷≠≤≥∞∴∵∽≒≡≈≪≫√∛∜∫∬∮∑∏∂∆∇∀∃∈∋∉⊂⊃⊆⊇∪∩∧∨¬⇒⇔" + "°℃℉′″¤¢£¥₩€＄＃＆＠©®™℗℡№" + "☆★○●◎◉◇◆□■△▲▽▼◁◀▷▶◈◐◑◒◓◔◕▣▤▥▦▧▨▩▪▫" + "←↑→↓↔↕↖↗↘↙↰↱↲↳↵⇐⇑⇒⇓⇔✓✔✕✖✗✘☐☑☒♠♤♣♧♥♡♦♢♩♪♫♬♭♯☀☁☂☃☎☏" + "!#$%&()*+,-./:;<=>?@[]^_`{|}~⌒〈〉《》「」『』【】〔〕（）［］｛｝")},
	{"그리스 / 러시아문자", unique("ⅰⅱⅲⅳⅴⅵⅶⅷⅸⅹⅺⅻⅠⅡⅢⅣⅤⅥⅦⅧⅨⅩⅪⅫ" + "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩ" + "αβγδεζηθικλμνξοπρσςτυφχψωϑϕϖ" + "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ" + "абвгдеёжзийклмнопрстуфхцчшщъыьэюя")},
	{"원 / 괄호문자", unique(ranges(0x3260, 0x327b) + ranges(0x3200, 0x321b) + ranges(0x24b6, 0x24e9) + ranges(0x249c, 0x24b5) + "⓪" + ranges(0x2460, 0x2473) + ranges(0x2474, 0x2487) + ranges(0x2776, 0x277f) + ranges(0x24eb, 0x24f4) + "⓿" + ranges(0x3251, 0x325f) + ranges(0x32b1, 0x32bf))},
	{"선 / 단위문자", unique(ranges(0x2500, 0x254b) + "═║╒╓╔╕╖╗╘╙╚╛╜╝╞╟╠╡╢╣╤╥╦╧╨╩╪╫╬╭╮╯╰╱╲╳" + "㎕㎖㎗ℓ㎘㎣㎤㎥㎦㎙㎚㎛㎜㎝㎞㎟㎠㎡㎢㏊㎍㎎㎏㏏㎈㎉㏈㎰㎱㎲㎳㎴㎵㎶㎷㎸㎹㎀㎁㎂㎃㎄㎺㎻㎼㎽㎾㎿㎐㎑㎒㎓㎔Ω㏀㏁㎩㎪㎫㎬㏔㏕㎮㎯㏂㏘㏖㏗㏙㏚㏛㏜㏝°℃℉µ‰‱㍱㍲㍳㍴㍵㍶")},
}

func ranges(a, b rune) string {
	s := make([]rune, 0, b-a+1)
	for i := a; i <= b; i++ {
		s = append(s, i)
	}
	return string(s)
}
func unique(s string) []rune {
	seen := map[rune]bool{}
	out := []rune{}
	for _, r := range s {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

var (
	user                    = syscall.NewLazyDLL("user32.dll")
	gdi                     = syscall.NewLazyDLL("gdi32.dll")
	kernel                  = syscall.NewLazyDLL("kernel32.dll")
	shell                   = syscall.NewLazyDLL("shell32.dll")
	hwnd, instance, appIcon uintptr
	fonts                   [3]uintptr
	scale                   int32 = 96
	cells                   []cell
	exitRect                RECT
	hovered                 rune
	selected                rune
	status                  = "문자를 클릭하면 클립보드에 복사됩니다."
	tracking                bool
	trayAdded               bool
	taskbarCreated          uint32
)

func u(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

var procCache = map[*syscall.LazyDLL]map[string]*syscall.LazyProc{}

//go:uintptrescapes
func call(d *syscall.LazyDLL, n string, a ...uintptr) uintptr {
	m := procCache[d]
	if m == nil {
		m = map[string]*syscall.LazyProc{}
		procCache[d] = m
	}
	f := m[n]
	if f == nil {
		f = d.NewProc(n)
		m[n] = f
	}
	v, _, _ := f.Call(a...)
	return v
}
func color(r, g, b uint32) uintptr { return uintptr(r | g<<8 | b<<16) }
func dip(v int32) int32            { return (v*scale + 48) / 96 }
func max(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}
func min(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}
func hit(r RECT, x, y int32) bool { return x >= r.L && x < r.R && y >= r.T && y < r.B }
func fill(dc uintptr, r RECT, c uintptr) {
	b := call(gdi, "CreateSolidBrush", c)
	call(user, "FillRect", dc, uintptr(unsafe.Pointer(&r)), b)
	call(gdi, "DeleteObject", b)
}
func outline(dc uintptr, r RECT, c uintptr) {
	b := call(gdi, "CreateSolidBrush", c)
	call(user, "FrameRect", dc, uintptr(unsafe.Pointer(&r)), b)
	call(gdi, "DeleteObject", b)
}
func font(size, weight int32, name string) uintptr {
	return call(gdi, "CreateFontW", uintptr(-size), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u(name))))
}
func draw(dc uintptr, s string, r RECT, f uintptr, c uintptr, flags uintptr) {
	old := call(gdi, "SelectObject", dc, f)
	call(gdi, "SetTextColor", dc, c)
	call(gdi, "SetBkMode", dc, 1)
	call(user, "DrawTextW", dc, uintptr(unsafe.Pointer(u(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|0x800)
	call(gdi, "SelectObject", dc, old)
}
func redraw() { call(user, "InvalidateRect", hwnd, 0, 0) }
func makeFonts() {
	for _, f := range fonts {
		if f != 0 {
			call(gdi, "DeleteObject", f)
		}
	}
	fonts = [3]uintptr{font(dip(13), 400, "Malgun Gothic"), font(dip(16), 700, "Malgun Gothic"), font(dip(21), 400, "Segoe UI Symbol")}
}
func layout(w, h int32) [4]RECT {
	m := dip(12)
	gap := dip(10)
	top := dip(40)
	bottom := h - dip(58)
	midX := (w - gap) / 2
	midY := (top + bottom - gap) / 2
	return [4]RECT{{m, top, midX, midY}, {midX + gap, top, w - m, midY}, {m, midY + gap, midX, bottom}, {midX + gap, midY + gap, w - m, bottom}}
}
func paint() {
	var ps PAINTSTRUCT
	dc := call(user, "BeginPaint", hwnd, uintptr(unsafe.Pointer(&ps)))
	defer call(user, "EndPaint", hwnd, uintptr(unsafe.Pointer(&ps)))
	var r RECT
	call(user, "GetClientRect", hwnd, uintptr(unsafe.Pointer(&r)))
	w, h := r.R, r.B
	if w < 1 || h < 1 {
		return
	}
	mem := call(gdi, "CreateCompatibleDC", dc)
	bmp := call(gdi, "CreateCompatibleBitmap", dc, uintptr(w), uintptr(h))
	old := call(gdi, "SelectObject", mem, bmp)
	defer func() {
		call(gdi, "SelectObject", mem, old)
		call(gdi, "DeleteObject", bmp)
		call(gdi, "DeleteDC", mem)
	}()
	bg := color(245, 247, 250)
	ink := color(28, 43, 61)
	navy := color(28, 69, 116)
	border := color(213, 222, 232)
	fill(mem, r, bg)
	draw(mem, "231 특수문자  |  원하는 문자를 클릭하여 복사하세요", RECT{dip(14), 0, w - dip(12), dip(38)}, fonts[1], navy, 0x24)
	cells = cells[:0]
	panels := layout(w, h)
	for i, g := range groups {
		pr := panels[i]
		fill(mem, pr, color(255, 255, 255))
		outline(mem, pr, border)
		titleRect := RECT{pr.L + 1, pr.T + 1, pr.R - 1, pr.T + dip(30)}
		fill(mem, titleRect, color(229, 237, 247))
		draw(mem, fmt.Sprintf("%s  (%d)", g.name, len(g.chars)), RECT{pr.L + dip(8), pr.T, pr.R - dip(4), titleRect.B}, fonts[1], navy, 0x24)
		grid := RECT{pr.L + dip(5), titleRect.B + dip(4), pr.R - dip(5), pr.B - dip(5)}
		n := int32(len(g.chars))
		cols := max(1, (grid.R-grid.L)/dip(25))
		if cols > 24 {
			cols = 24
		}
		rows := (n + cols - 1) / cols
		if rows < 1 {
			rows = 1
		}
		// All characters stay visible, including on small or high-DPI screens.
		gw, gh := grid.R-grid.L, grid.B-grid.T
		if gw <= 0 || gh <= 0 {
			continue
		}
		cellH := gh / rows
		cellH = min(cellH, dip(32))
		cellH = max(cellH, 1)
		fs := min(dip(22), min(gw/cols-dip(3), cellH-dip(3)))
		fs = max(fs, 7)
		face := "Segoe UI Symbol"
		if i == 2 {
			face = "Malgun Gothic"
		}
		cf := font(fs, 400, face)
		for j, ch := range g.chars {
			col, row := int32(j)%cols, int32(j)/cols
			cr := RECT{grid.L + gw*col/cols, grid.T + row*cellH, grid.L + gw*(col+1)/cols, grid.T + (row+1)*cellH}
			cells = append(cells, cell{cr, ch})
			cc := ink
			bc := border
			if ch == selected {
				fill(mem, cr, color(203, 230, 218))
				bc = color(64, 146, 105)
				cc = color(18, 92, 57)
			} else if ch == hovered {
				fill(mem, cr, color(220, 234, 253))
				bc = color(84, 133, 193)
			}
			outline(mem, cr, bc)
			draw(mem, string(ch), cr, cf, cc, 0x25)
		}
		call(gdi, "DeleteObject", cf)
	}
	footer := RECT{dip(12), h - dip(48), w - dip(12), h - dip(10)}
	fill(mem, footer, color(233, 239, 246))
	exitRect = RECT{w - dip(103), h - dip(46), w - dip(13), h - dip(12)}
	draw(mem, status, RECT{footer.L + dip(10), footer.T, exitRect.L - dip(7), footer.B}, fonts[0], color(19, 103, 66), 0x24|0x8000)
	fill(mem, exitRect, navy)
	draw(mem, "종료", exitRect, fonts[1], color(255, 255, 255), 0x25)
	call(gdi, "BitBlt", dc, 0, 0, uintptr(w), uintptr(h), mem, 0, 0, 0x00CC0020)
}
func copyChar(ch rune) bool {
	s, _ := syscall.UTF16FromString(string(ch))
	var ok uintptr
	for i := 0; i < 8; i++ {
		ok = call(user, "OpenClipboard", hwnd)
		if ok != 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if ok == 0 {
		return false
	}
	defer call(user, "CloseClipboard")
	size := uintptr(len(s) * 2)
	h := call(kernel, "GlobalAlloc", 2, size)
	if h == 0 {
		return false
	}
	ptr := call(kernel, "GlobalLock", h)
	if ptr == 0 {
		call(kernel, "GlobalFree", h)
		return false
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(s)), s)
	call(kernel, "GlobalUnlock", h)
	if call(user, "EmptyClipboard") == 0 {
		call(kernel, "GlobalFree", h)
		return false
	}
	if call(user, "SetClipboardData", 13, h) == 0 {
		call(kernel, "GlobalFree", h)
		return false
	}
	return true
}
func show() { call(user, "ShowWindow", hwnd, 9); call(user, "SetForegroundWindow", hwnd); redraw() }
func tray(add bool) {
	var n NOTIFYICONDATA
	n.Size = uint32(unsafe.Sizeof(n))
	n.Hwnd = hwnd
	n.ID = 1
	n.Flags = 7
	n.Callback = wmTray
	n.Icon = appIcon
	t, _ := syscall.UTF16FromString(appName + " - 클릭하여 열기")
	copy(n.Tip[:], t)
	if add {
		trayAdded = call(shell, "Shell_NotifyIconW", 0, uintptr(unsafe.Pointer(&n))) != 0
	} else {
		call(shell, "Shell_NotifyIconW", 2, uintptr(unsafe.Pointer(&n)))
		trayAdded = false
	}
}
func mouse(l uintptr) (int32, int32) {
	return int32(int16(l & 0xffff)), int32(int16((l >> 16) & 0xffff))
}
func proc(h uintptr, msg uint32, w, l uintptr) uintptr {
	if hwnd == 0 {
		hwnd = h
	}
	switch msg {
	case 0x000f:
		paint()
		return 0
	case 0x0014:
		return 1
	case 0x0005:
		if w != 1 {
			redraw()
		}
		return 0
	case 0x0200:
		if !tracking {
			t := TRACKMOUSEEVENT{uint32(unsafe.Sizeof(TRACKMOUSEEVENT{})), 2, h, 0}
			tracking = call(user, "TrackMouseEvent", uintptr(unsafe.Pointer(&t))) != 0
		}
		x, y := mouse(l)
		var ch rune
		for _, c := range cells {
			if hit(c.rect, x, y) {
				ch = c.ch
				break
			}
		}
		if ch != hovered {
			hovered = ch
			redraw()
		}
		if ch != 0 || hit(exitRect, x, y) {
			call(user, "SetCursor", call(user, "LoadCursorW", 0, 32649))
		} else {
			call(user, "SetCursor", call(user, "LoadCursorW", 0, 32512))
		}
		return 0
	case 0x02a3:
		tracking = false
		hovered = 0
		redraw()
		return 0
	case 0x0202:
		x, y := mouse(l)
		if hit(exitRect, x, y) {
			call(user, "DestroyWindow", h)
			return 0
		}
		for _, c := range cells {
			if hit(c.rect, x, y) {
				if copyChar(c.ch) {
					selected = c.ch
					status = fmt.Sprintf("복사되었습니다:  %c   (U+%04X)   |   Ctrl+V로 붙여넣기", c.ch, c.ch)
				} else {
					status = "복사하지 못했습니다. 잠시 후 다시 클릭해 주세요."
				}
				redraw()
				break
			}
		}
		return 0
	case 0x0100:
		if w == 27 {
			call(user, "ShowWindow", h, 6)
			return 0
		}
	case 0x0010:
		call(user, "ShowWindow", h, 6)
		return 0 // title-bar X minimizes; explicit 종료 exits.
	case 0x0002:
		if trayAdded {
			tray(false)
		}
		for _, f := range fonts {
			if f != 0 {
				call(gdi, "DeleteObject", f)
			}
		}
		call(user, "PostQuitMessage", 0)
		return 0
	case wmTray:
		if l == 0x0202 || l == 0x0203 {
			show()
		}
		return 0
	case wmShow:
		show()
		return 0
	case 0x02e0:
		scale = int32(w & 0xffff)
		if scale < 96 {
			scale = 96
		}
		makeFonts()
		rr := (*RECT)(unsafe.Pointer(l))
		call(user, "SetWindowPos", h, 0, uintptr(rr.L), uintptr(rr.T), uintptr(rr.R-rr.L), uintptr(rr.B-rr.T), 0x14)
		return 0
	default:
		if msg == taskbarCreated && msg != 0 {
			tray(true)
			return 0
		}
	}
	return call(user, "DefWindowProcW", h, uintptr(msg), w, l)
}
func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	mutex, _, err := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(u("Local\\231SpecialCharacter_v1"))))
	if mutex != 0 {
		defer call(kernel, "CloseHandle", mutex)
	}
	if err == syscall.Errno(183) {
		for i := 0; i < 30; i++ {
			old := call(user, "FindWindowW", uintptr(unsafe.Pointer(u(className))), 0)
			if old != 0 {
				call(user, "AllowSetForegroundWindow", 0xffffffff)
				call(user, "ShowWindow", old, 9)
				call(user, "SetForegroundWindow", old)
				call(user, "PostMessageW", old, wmShow, 0, 0)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		return
	}
	if f := user.NewProc("SetProcessDpiAwarenessContext"); f.Find() == nil {
		f.Call(^uintptr(3))
	} else {
		call(user, "SetProcessDPIAware")
	}
	if f := user.NewProc("GetDpiForSystem"); f.Find() == nil {
		v, _, _ := f.Call()
		if v >= 96 {
			scale = int32(v)
		}
	}
	instance = call(kernel, "GetModuleHandleW", 0)
	appIcon = call(user, "LoadIconW", instance, 1)
	if appIcon == 0 {
		appIcon = call(user, "LoadIconW", 0, 32512)
	}
	wc := WNDCLASSEX{Size: uint32(unsafe.Sizeof(WNDCLASSEX{})), Style: 3, WndProc: syscall.NewCallback(proc), Instance: instance, Icon: appIcon, Cursor: call(user, "LoadCursorW", 0, 32512), ClassName: u(className), SmallIcon: appIcon}
	if call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&wc))) == 0 {
		return
	}
	makeFonts()
	taskbarCreated = uint32(call(user, "RegisterWindowMessageW", uintptr(unsafe.Pointer(u("TaskbarCreated")))))
	var work RECT
	call(user, "SystemParametersInfoW", 0x30, 0, uintptr(unsafe.Pointer(&work)), 0)
	if work.R <= work.L {
		work = RECT{0, 0, 1280, 720}
	}
	ww, wh := work.R-work.L, work.B-work.T
	width, height := min(dip(1060), ww-dip(16)), min(dip(780), wh-dip(16))
	x, y := work.L+(ww-width)/2, work.T+(wh-height)/2
	// Fixed size popup with a normal taskbar button, minimize button and tray icon.
	hwnd = call(user, "CreateWindowExW", 0x40000, uintptr(unsafe.Pointer(u(className))), uintptr(unsafe.Pointer(u(windowTitle))), 0x00CA0000, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, instance, 0)
	if hwnd == 0 {
		return
	}
	tray(true)
	call(user, "ShowWindow", hwnd, 5)
	call(user, "UpdateWindow", hwnd)
	var m MSG
	for {
		v := int32(call(user, "GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0))
		if v <= 0 {
			break
		}
		call(user, "TranslateMessage", uintptr(unsafe.Pointer(&m)))
		call(user, "DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
}
