package app

import (
	"errors"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"rsc.io/qr"

	"lilt/internal/media/netease"
	"lilt/internal/ui/base/appui"
	"lilt/internal/ui/base/theme"
)

// neteaseLoginState is a NetEase login under way: a QR code to scan, or a
// cookie pasted from a browser.
type neteaseLoginState struct {
	Open     bool
	Gen      int // counts logins, to stop the polls of closed ones
	Key      string
	Code     *qr.Code
	Status   int // a QR state, or 0 while the code loads
	Scanner  string
	Err      string
	Finished bool

	Cookie     bool
	CookieText string
	CookieBusy bool
	CookieErr  string
}

// restoreNeteaseSession signs in with the session kept from an earlier run,
// without holding up the window.
func (a *app) restoreNeteaseSession() {
	go func() {
		if !netease.RestoreSession() {
			return
		}
		prof, err := netease.Account()
		if err != nil || prof == nil {
			return
		}
		a.post(func() {
			a.neteaseSignedIn(prof)
		})
	}()
}

// neteaseSignedIn applies a NetEase account on the main thread.
func (a *app) neteaseSignedIn(prof *netease.Profile) {
	a.neProfile = netease.ToProfile(prof)
	a.likedNE = nil
	a.neMine, a.neSaved = nil, nil
	a.rebuildLiked()
	if prof != nil {
		a.toast = "网易云音乐登录成功，用于补充搜索"
		a.redraw()
	}
	a.searches = map[route]*searchData{}
	if a.route.Page == pageSearch {
		a.loadSearch(a.route, true)
	}
	a.redraw()
}

// openNeteaseLogin begins a login with a new QR code.
func (a *app) openNeteaseLogin() {
	a.neLogin = neteaseLoginState{Open: true, Gen: a.neLogin.Gen + 1}
	gen := a.neLogin.Gen
	go func() {
		key, err := netease.QRKey()
		var code *qr.Code
		if err == nil {
			code, err = qr.Encode(netease.LoginURL(key), qr.M)
		}
		a.post(func() {
			if gen != a.neLogin.Gen {
				return
			}
			if err != nil {
				a.neLogin.Err = "无法获取二维码，请检查网络"
				return
			}
			a.neLogin.Key, a.neLogin.Code, a.neLogin.Status = key, code, netease.QRWaiting
			a.pollNeteaseLogin(gen, key)
		})
	}()
}

// pollNeteaseLogin asks every two seconds whether the code was scanned,
// until the login ends or the dialog closes.
func (a *app) pollNeteaseLogin(gen int, key string) {
	go func() {
		for {
			time.Sleep(2 * time.Second)
			code, msg, name, _, err := netease.QRCheck(key)
			var prof *netease.Profile
			if code == netease.QRConfirmed {
				_ = netease.SaveSession()
				prof, _ = netease.Account()
			}
			done := make(chan bool, 1)
			a.post(func() {
				l := &a.neLogin
				if gen != l.Gen || !l.Open {
					done <- true
					return
				}
				switch {
				case err != nil:
					// Try again: the network may come back.
				case code == netease.QRConfirmed:
					l.Status, l.Finished = code, true
					if prof == nil {
						l.Err = "未能获取网易云账号，请刷新二维码"
						break
					}
					a.neteaseSignedIn(prof)
					a.closeNeteaseLoginSoon(gen)
				case code == netease.QRExpired || code == netease.QRWaiting || code == netease.QRScanned:
					l.Status = code
					if name != "" {
						l.Scanner = name
					}
				default:
					l.Err = msg
					if l.Err == "" {
						l.Err = "登录失败，请稍后再试"
					}
				}
				done <- l.Status == netease.QRExpired || l.Finished || l.Err != ""
			})
			if <-done {
				return
			}
		}
	}()
}

func (a *app) closeNeteaseLoginSoon(gen int) {
	go func() {
		time.Sleep(1200 * time.Millisecond)
		a.post(func() {
			if gen == a.neLogin.Gen {
				a.neLogin.Open = false
			}
		})
	}()
}

func (a *app) signOutNetease() {
	a.neLogin.Gen++
	a.neProfile = nil
	a.likedNE = nil
	a.neMine, a.neSaved = nil, nil
	a.rebuildLiked()
	go netease.Logout()
	a.redraw()
}

// importNeteaseCookie signs in with the MUSIC_U cookie pasted in the dialog.
func (a *app) importNeteaseCookie() {
	l := &a.neLogin
	if l.CookieBusy || strings.TrimSpace(l.CookieText) == "" {
		return
	}
	l.CookieBusy, l.CookieErr = true, ""
	gen, text := l.Gen, l.CookieText
	go func() {
		prof, err := netease.ImportCookie(text)
		a.post(func() {
			l := &a.neLogin
			if gen != l.Gen {
				return
			}
			l.CookieBusy = false
			switch {
			case errors.Is(err, netease.ErrBadCookie):
				l.CookieErr = "Cookie 无效或已过期，请重新复制 MUSIC_U"
			case prof == nil:
				l.CookieErr = "无法验证 Cookie，请检查网络"
			default:
				l.CookieText, l.Finished, l.Scanner = "", true, prof.Nickname
				a.neteaseSignedIn(prof)
				a.closeNeteaseLoginSoon(gen)
			}
		})
	}()
}

// neteaseLoginDialog shows the QR code to scan with the NetEase app, or the
// field for a browser's session cookie.
func (a *app) neteaseLoginDialog(c *ui.Context) {
	l := &a.neLogin
	if !l.Open {
		if l.Key != "" {
			l.Gen++
			l.Key = ""
		}
		return
	}
	p := a.pal
	ui.DialogBase(c.Key("netease-login"), &l.Open, func(backdrop, panel ui.Element) {
		backdrop.Background(theme.Ink.Alpha(0.35))
		panel.Width(340).Padding(28, 28, 26, 28).Gap(6).AlignItems(ui.Center)
		a.pane(panel, 20, false)
		if l.Cookie && !l.Finished {
			a.neteaseCookieFace(c, panel)
			return
		}
		title, sub := "扫码登录", "打开网易云音乐 App，扫一扫登录"
		switch {
		case l.Finished:
			title, sub = "登录成功", "欢迎回来，"+a.neteaseProfileName()
		case l.Err != "":
			title, sub = "登录失败", l.Err
		case l.Status == netease.QRScanned:
			title, sub = "扫描成功", "请在手机上确认登录"
		case l.Status == netease.QRExpired:
			sub = "二维码已失效"
		}
		ui.Text(c, title).FontSize(20).FontWeight(700)
		ui.Text(c, sub).Width(284).MaxLines(3).FontSize(13).TextColor(p.Muted).TextAlign(ui.Center).Margin(0, 0, 14, 0)
		ui.Box(c).Size(212, 212).Radius(14).Background(theme.Paper).Border(1, p.Hairline).Children(func() {
			if l.Code != nil {
				code := l.Code
				opacity := float32(1)
				if l.Status == netease.QRScanned || l.Status == netease.QRExpired || l.Finished || l.Err != "" {
					opacity = 0.12
				}
				ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Opacity(opacity).
					Draw(func(pt *ui.Painter, r ui.Rect) { drawNeteaseQR(pt, r, code, 14) })
			} else if l.Err == "" {
				ui.Text(c, "正在获取二维码…").FontSize(12.5).TextColor(p.Muted)
			}
			ui.Column(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Center().Gap(10).Children(func() {
				switch {
				case l.Status == netease.QRExpired || l.Err != "":
					if appui.PillButton(c.Key("refresh"), appui.IconRepeat, "刷新二维码", p.Accent, p.OnAccent).Clicked() {
						a.openNeteaseLogin()
					}
				case l.Finished || l.Status == netease.QRScanned:
					if l.Scanner != "" {
						ui.Text(c, l.Scanner).FontSize(14).FontWeight(600)
					}
				}
			})
		})
		if !l.Finished && neteaseTextLink(c, "没有手机 App？使用 Cookie 登录", p.Muted).Clicked() {
			l.Cookie, l.CookieErr = true, ""
		}
	})
}

// neteaseCookieFace is the login dialog's field for a browser's MUSIC_U cookie.
func (a *app) neteaseCookieFace(c *ui.Context, panel ui.Element) {
	p := a.pal
	l := &a.neLogin
	panel.AlignItems(ui.Stretch)
	ui.Text(c, "Cookie 登录").FontSize(20).FontWeight(700).TextAlign(ui.Center)
	ui.Text(c, "在浏览器登录 music.163.com，从开发者工具复制 Cookie 里的 MUSIC_U，粘贴到下面").
		FontSize(12.5).TextColor(p.Muted).LineHeight(1.45).TextAlign(ui.Center).Margin(0, 0, 12, 0)
	in := ui.TextInput(c.Key("cookie"), &l.CookieText).Placeholder("MUSIC_U=… 或整段 Cookie").Label("Cookie").
		Password().FontSize(13).AutoFocus().Disabled(l.CookieBusy)
	if in.Submitted() {
		a.importNeteaseCookie()
	}
	if l.CookieErr != "" {
		ui.Text(c, l.CookieErr).FontSize(12).TextColor(ui.Hex("#e5484d")).LineHeight(1.4).Margin(4, 0, 0, 0)
	}
	ui.Text(c, "Cookie 等同于账号密码，不要发给任何人。它只保存在本机的系统凭据里。").
		FontSize(11.5).TextColor(p.Faint).LineHeight(1.45).Margin(8, 0, 0, 0)
	ui.Row(c).Gap(10).AlignItems(ui.Center).Margin(16, 0, 0, 0).Children(func() {
		if neteaseTextLink(c.Key("to-qr"), "返回扫码登录", p.Muted).Clicked() {
			l.Cookie, l.CookieErr = false, ""
		}
		ui.Box(c).Grow(1)
		label := "登录"
		if l.CookieBusy {
			label = "正在验证…"
		}
		if appui.PillButton(c.Key("cookie-ok"), nil, label, p.Accent, p.OnAccent).Clicked() &&
			!l.CookieBusy && strings.TrimSpace(l.CookieText) != "" {
			a.importNeteaseCookie()
		}
	})
}

func (a *app) neteaseProfileName() string {
	if a.neProfile == nil {
		return ""
	}
	return a.neProfile.Nickname
}

// drawNeteaseQR draws a QR code in r as crisp squares on white.
func drawNeteaseQR(pt *ui.Painter, r ui.Rect, code *qr.Code, pad float32) {
	n := code.Size
	cell := (min(r.W, r.H) - 2*pad) / float32(n)
	x0 := r.X + (r.W-cell*float32(n))/2
	y0 := r.Y + (r.H-cell*float32(n))/2
	ink := ui.Hex("#141416")
	for y := range n {
		for x := range n {
			if code.Black(x, y) {
				pt.Fill(ui.Rect{X: x0 + float32(x)*cell, Y: y0 + float32(y)*cell, W: cell + 0.3, H: cell + 0.3}, ink, 0)
			}
		}
	}
}

// neteaseTextLink is a line of small words that does something when clicked.
func neteaseTextLink(c *ui.Context, label string, fg ui.Color) ui.Element {
	b := ui.ButtonBase(c).Padding(4, 2).FocusRing(false).Label(label)
	underline := b.Hovered()
	b.Children(func() {
		t := ui.Text(c, label).FontSize(12).TextColor(fg)
		if underline {
			t.Underline()
		}
	})
	return b
}
