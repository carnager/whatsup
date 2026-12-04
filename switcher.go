package main

import (
	"encoding/json"
	"sort"
	"strings"
	"unicode"
)

// The quick switcher (Ctrl+K): type a few letters of a chat or contact,
// Enter opens it. With nothing typed it lists recent chats, the open one
// last, so Ctrl+K Enter goes back to the previous chat.

type switchItem struct {
	JID      string `json:"jid"`
	Name     string `json:"name"`
	Sub      string `json:"sub"`
	Avatar   string `json:"avatar"`
	Initials string `json:"initials"`
	Tint     string `json:"tint"`
	Unread   int    `json:"unread"`
	Contact  bool   `json:"contact"`
	Number   bool   `json:"number"` // a typed phone number without a chat: starts one
	Archived bool   `json:"archived"`
}

const switcherMax = 30

// matchScore ranks how well name matches q (lower is better, -1 = no match):
// 0 the name starts with q, 1 a word starts with q, 2 q appears inside,
// 3 q's letters appear in order ("bkc" finds "Bike club").
func matchScore(name, q string) int {
	n := strings.ToLower(name)
	switch {
	case strings.HasPrefix(n, q):
		return 0
	case wordPrefix(n, q):
		return 1
	case strings.Contains(n, q):
		return 2
	case subsequence(n, q):
		return 3
	}
	return -1
}

func wordPrefix(n, q string) bool {
	prev := ' '
	for i, r := range n {
		if !unicode.IsLetter(prev) && !unicode.IsDigit(prev) && (unicode.IsLetter(r) || unicode.IsDigit(r)) &&
			strings.HasPrefix(n[i:], q) {
			return true
		}
		prev = r
	}
	return false
}

func subsequence(n, q string) bool {
	qr := []rune(q)
	i := 0
	for _, r := range n {
		if i < len(qr) && r == qr[i] {
			i++
		}
	}
	return i == len(qr)
}

func (a *App) switcherItems(query string) []switchItem {
	q := strings.ToLower(strings.TrimSpace(query))
	// a typed phone number matches chats and contacts by number
	pq, isPhone := phoneQuery(q)
	num := ""
	if isPhone {
		num = normalizeNumber(q, a.wa.ownJID().User)
	}
	user := func(jid string) string { u, _, _ := strings.Cut(jid, "@"); return u }
	score := func(name, jid string) int {
		if isPhone {
			if pq != "" && strings.Contains(user(jid), pq) {
				return 0
			}
			return -1
		}
		return matchScore(name, q)
	}
	known := false // the typed number already has a chat or contact
	chats := a.store.Chats()
	// recency, not the sidebar's pinned-first order
	sort.SliceStable(chats, func(i, j int) bool { return chats[i].LastTS > chats[j].LastTS })

	type scored struct {
		it    switchItem
		score int
		order int
	}
	var out []scored
	have := map[string]bool{}
	for i, c := range chats {
		have[c.JID] = true
		name := c.Name
		if name == "" {
			name = a.wa.DisplayName(c.JID)
		}
		sc := 0
		if q != "" {
			if sc = score(name, c.JID); sc < 0 {
				continue
			}
			if num != "" && user(c.JID) == num && !strings.HasSuffix(c.JID, "@g.us") {
				known, sc = true, -1 // the typed number's own chat comes first
			}
		} else if c.JID == a.current {
			sc = 1 // the open chat goes last
		}
		sub := shortTime(c.LastTS)
		if strings.HasSuffix(c.JID, "@g.us") {
			sub = "Group · " + sub
		}
		out = append(out, scored{switchItem{JID: c.JID, Name: name, Sub: sub, Avatar: a.avatars.Get(c.JID),
			Initials: initials(name), Tint: nameColor(c.JID), Unread: c.Unread, Archived: c.Archived}, sc, i})
	}
	if q != "" {
		for i, ct := range a.contactList() {
			if have[ct.JID] {
				continue
			}
			s := score(ct.Name, ct.JID)
			if s < 0 {
				continue
			}
			u := user(ct.JID)
			if num != "" && u == num {
				known, s = true, -1
			}
			// after every chat with the same score
			out = append(out, scored{switchItem{JID: ct.JID, Name: ct.Name, Sub: "+" + u, Avatar: a.avatars.Get(ct.JID),
				Initials: initials(ct.Name), Tint: nameColor(ct.JID), Contact: true}, s, len(chats) + i})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score < out[j].score
		}
		return out[i].order < out[j].order
	})
	items := make([]switchItem, 0, switcherMax)
	if num != "" && !known {
		items = append(items, switchItem{JID: num, Name: "Message +" + num, Sub: "Start a new chat with this number",
			Initials: "+", Tint: "#7bc862", Number: true})
	}
	for _, s := range out {
		if len(items) == switcherMax {
			break
		}
		items = append(items, s.it)
	}
	return items
}

func (a *App) refreshSwitcher(query string) {
	b, _ := json.Marshal(a.switcherItems(query))
	a.set("switcherItems", string(b))
}
