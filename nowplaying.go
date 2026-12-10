package main

import (
	"errors"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// "/np" sends what Melody is playing. Only Melody is asked, so a video in a
// browser tab can never end up in a chat.
const melodyBus = "org.mpris.MediaPlayer2.melody"

func isNowPlaying(text string) bool { return strings.EqualFold(text, "/np") }

func melodyNowPlaying() (string, error) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return "", err
	}
	obj := conn.Object(melodyBus, "/org/mpris/MediaPlayer2")
	get := func(name string) (dbus.Variant, error) {
		var v dbus.Variant
		done := make(chan error, 1)
		go func() {
			done <- obj.Call("org.freedesktop.DBus.Properties.Get", 0, "org.mpris.MediaPlayer2.Player", name).Store(&v)
		}()
		select {
		case err := <-done:
			return v, err
		case <-time.After(2 * time.Second):
			return v, errors.New("Melody isn't responding")
		}
	}
	status, err := get("PlaybackStatus")
	if err != nil {
		return "", errors.New("Melody isn't running")
	}
	if s, _ := status.Value().(string); s == "Stopped" {
		return "", errors.New("nothing is playing in Melody")
	}
	mv, err := get("Metadata")
	if err != nil {
		return "", err
	}
	meta, _ := mv.Value().(map[string]dbus.Variant)
	str := func(k string) string {
		switch v := meta[k].Value().(type) {
		case string:
			return v
		case []string:
			return strings.Join(v, ", ")
		}
		return ""
	}
	np := formatNowPlaying(str("xesam:artist"), str("xesam:title"), str("xesam:album"))
	if np == "" {
		return "", errors.New("nothing is playing in Melody")
	}
	return np, nil
}

// formatNowPlaying gives one line like
// `🎶 Listening to *Artist* – _Title_ (from album "Album")`, using WhatsApp's
// own bold and italic so it stands out from ordinary chatter.
func formatNowPlaying(artist, title, album string) string {
	oneLine := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	artist, title, album = oneLine(artist), oneLine(title), oneLine(album)
	if title == "" {
		return ""
	}
	s := "🎶 Listening to "
	if artist != "" {
		s += wrapMarker(artist, "*") + " – "
	}
	s += wrapMarker(title, "_")
	if album != "" {
		s += ` (from album "` + album + `")`
	}
	return s
}

// wrapMarker formats s with a WhatsApp marker, unless s already contains that
// marker, which would end the formatting early and show stray characters.
func wrapMarker(s, m string) string {
	if strings.Contains(s, m) {
		return s
	}
	return m + s + m
}
