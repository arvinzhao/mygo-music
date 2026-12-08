package app

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"mygo-music/internal/local"
	"mygo-music/internal/music"
)

// copyText puts text on the clipboard; tests replace it.
var copyText = func(text string) error { return mygo.Clipboard.Write(transfer.TextData(text)) }

// songMenu is three dots that open the menu of tr.
func (a *app) songMenu(tr *music.Track, size float32, color s.Color) ui.Element {
	b := iconButton(iconMore, size, color, T("More"))
	b.Menu(a.songItems(tr, ""))
	return b
}

// songItems builds the menu of what can be done with tr, behind its dots
// or a right click on its row: copying its title, its title with its
// artists, or the link to its page, downloading it, opening its artists',
// album's or show's, and adding it to a playlist or taking it out of pid, the
// playlist it is listed in, if set; as far as its source can.
func (a *app) songItems(tr *music.Track, pid string) func(m *ui.Menu) {
	return func(m *ui.Menu) {
		lib := a.trackLib(tr)
		m.Item(T("Copy Title")).OnClick(func() {
			copyText(tr.Name)
		})
		if names := tr.ArtistNames(); names != "" {
			m.Item(T("Copy Title and Artists")).OnClick(func() {
				copyText(tr.Name + " - " + names)
			})
		}
		if tr.URL != "" {
			m.Separator()
			m.Item(T("Copy Link")).OnClick(func() {
				copyText(tr.URL)
			})
		}
		if a.canDownload(tr) {
			m.Separator()
			m.Item(T("Download…")).OnClick(func() {
				a.download(*tr)
			})
		}
		// Its artists', album's and show's pages, those the source has.
		linked := tr.Album.ID != "" && lib.can("album") || tr.ShowID != "" && lib.can("show")
		for _, ar := range tr.Artists {
			linked = linked || ar.ID != "" && lib.can("artist")
		}
		if linked {
			m.Separator()
		}
		if tr.ShowID != "" && lib.can("show") {
			m.Item(T("Go to Podcast")).OnClick(func() {
				a.openPage(route{page: pageShow, src: lib.id, id: tr.ShowID})
			})
		}
		for _, ar := range tr.Artists {
			ar := ar
			if ar.ID != "" && lib.can("artist") {
				m.Item(Tf("Go to Artist: %s", ar.Name)).OnClick(func() {
					a.openArtist(lib.id, ar.ID)
				})
			}
		}
		if tr.Album.ID != "" && lib.can("album") {
			m.Item(Tf("Go to Album: %s", tr.Album.Name)).OnClick(func() {
				a.openPage(route{page: pageAlbum, src: lib.id, id: tr.Album.ID})
			})
		}
		a.playlistItems(m, tr, pid)
		// A file of this computer is the app's to delete; one at a source
		// isn't.
		if lib.id == local.ID && a.local != nil {
			m.Separator()
			m.Item(T("Delete Song…")).OnClick(func() {
				a.confirmDeleteSong(tr)
			})
		}
	}
}

// songDeleteDialog is whether to delete a song's file, and which.
type songDeleteDialog struct {
	open *ui.Signal[bool]
	rev  *ui.Signal[int]
	id   string
	name string
}

// confirmDeleteSong asks whether to delete the file of tr from this computer.
func (a *app) confirmDeleteSong(tr *music.Track) {
	d := &a.deletingSong
	d.id, d.name = tr.ID, tr.Name
	d.open.Set(true)
	bump(d.rev)
}

// deleteSongChosen deletes the song the dialog asked about, with its file,
// which the scan that follows lists no more.
func (a *app) deleteSongChosen() {
	d := &a.deletingSong
	id := d.id
	d.open.Set(false)
	go func() {
		err := a.local.Delete(id)
		a.post(func() {
			if err != nil {
				log.Printf("local: deleting %s: %v", id, err)
				a.toast.Set(T("Couldn't delete the song. Try again later."))
				return
			}
			a.toast.Set(T("Song deleted"))
		})
	}()
}

// deleteSongDialog asks whether to delete a song's file, which can't be
// undone.
func (a *app) deleteSongDialog() {
	p := a.pal
	d := &a.deletingSong
	ui.DialogBase(d.open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.35)))
		panel.Key("song-delete").Style(
			s.Width(360), s.Padding(24), s.Radius(18), s.Gap(8),
			s.Background(p.bg), s.BorderWidth(1), s.BorderColor(p.hairline),
			s.Shadow(s.BoxShadow{X: 0, Y: 24, Blur: 60, Spread: -12, Color: s.RGBA(0, 0, 0, 0.4)}),
			dialogAnim,
			s.Enter(s.Opacity(0), s.Scale(0.94)),
			s.Exit(s.Opacity(0), s.Scale(0.96)),
		)
		ui.Text(T("Delete Song")).Style(s.FontSize(17), s.FontWeight(700))
		ui.Text(func() string {
			d.rev.Get()
			return Tf("Delete the song “%s” from this computer? This can't be undone.", d.name)
		}).Style(s.FontSize(13), s.TextColor(p.muted), s.LineHeight(1.45))
		ui.Row().Style(s.Gap(10), s.Justify(s.End), s.Margin(8, 0, 0, 0)).Children(func() {
			pillButton(nil, T("Cancel"), p.subtle, p.text).Key("cancel").OnClick(func() {
				d.open.Set(false)
			})
			pillButton(nil, T("Delete"), p.accent, p.onAccent).Key("delete").OnClick(func() {
				a.deleteSongChosen()
			})
		})
	})
}
