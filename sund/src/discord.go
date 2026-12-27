package main

import (
	"context"
	"fmt"
	dg "github.com/bwmarrin/discordgo"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ticket struct {
	Owner, Guild, Message string
	Hits                  []MovieHit
	Until                 int64
	Choice                int
}
type bot struct {
	cfg     DiscordSettings
	lock    sync.Mutex
	tickets map[string]*ticket
	last    map[string]int64
	ctx     context.Context
	cancel  context.CancelFunc
}

var activeBot *bot
var discordStatus = "Avstängd"

func syncBot() {
	if activeBot != nil {
		activeBot.cancel()
		activeBot = nil
	}
	discordStatus = "Avstängd"
	if !d.Discord.Enabled {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	b := &bot{cfg: d.Discord, ctx: ctx, cancel: cancel, tickets: map[string]*ticket{}, last: map[string]int64{}}
	activeBot = b
	discordStatus = "Ansluter…"
	go b.connect()
}
func (b *bot) status(s string) {
	mu.Lock()
	defer mu.Unlock()
	if activeBot != b {
		return
	}
	if discordStatus != s {
		discordStatus = s
		logEvent("Discord", s)
		save()
	}
}
func (b *bot) connect() {
	for b.ctx.Err() == nil {
		s, e := dg.New("Bot " + b.cfg.Token)
		if e != nil {
			b.status("Kontrollera botens token")
			return
		}
		s.Identify.Intents = dg.IntentsGuildMessages | dg.IntentMessageContent
		s.StateEnabled = false
		s.ShouldReconnectOnError = false
		s.LogLevel = -1
		disconnected := make(chan struct{}, 1)
		s.AddHandler(func(_ *dg.Session, _ *dg.Disconnect) {
			select {
			case disconnected <- struct{}{}:
			default:
			}
		})
		s.AddHandler(b.message)
		s.AddHandler(b.click)
		if e = s.Open(); e == nil {
			if b.ctx.Err() != nil {
				s.Close()
				return
			}
			channel, err := s.Channel(b.cfg.Channel)
			if err != nil || channel == nil || channel.Type != dg.ChannelTypeGuildText {
				b.status("Kontrollera kanal-ID och behörigheten Visa kanal")
				s.Close()
			} else {
				b.status("Ansluten")
				select {
				case <-b.ctx.Done():
					s.Close()
					return
				case <-disconnected:
				}
				b.status("Frånkopplad · försöker igen")
			}
		} else {
			b.status("Anslutning misslyckades · kontrollera token, Message Content Intent och nätverket")
		}
		select {
		case <-b.ctx.Done():
			return
		case <-time.After(time.Minute):
		}
	}
}
func botQuery(content string) (string, string) {
	fields := strings.Fields(content)
	if len(fields) < 2 || strings.ContainsAny(content, "\r\n") {
		return "", ""
	}
	kind := ""
	switch strings.ToLower(fields[0]) {
	case "!film":
		kind = "Film"
	case "!tv":
		kind = "TV"
	case "!sök", "!sok":
	default:
		return "", ""
	}
	q := strings.Join(fields[1:], " ")
	if !validQuery(q) {
		return "", ""
	}
	return q, kind
}
func (b *bot) accepts(m *dg.Message) bool {
	return m != nil && m.ChannelID == b.cfg.Channel && m.GuildID != "" && m.Author != nil && !m.Author.Bot && m.WebhookID == "" && m.Type == dg.MessageTypeDefault
}
func (b *bot) reserve(user string) bool {
	b.lock.Lock()
	defer b.lock.Unlock()
	t := now()
	for k, r := range b.tickets {
		if r.Until <= t {
			delete(b.tickets, k)
		}
	}
	for k, at := range b.last {
		if t-at >= 5 {
			delete(b.last, k)
		}
	}
	if len(b.tickets) >= 200 || len(b.last) >= 20 || b.last[user] != 0 {
		return false
	}
	b.last[user] = t
	return true
}
func button(id, label string, style dg.ButtonStyle) dg.MessageComponent {
	return dg.Button{Label: label, Style: style, CustomID: "sund:" + id}
}
func row(buttons ...dg.MessageComponent) []dg.MessageComponent {
	return []dg.MessageComponent{dg.ActionsRow{Components: buttons}}
}
func hitDetails(h MovieHit) string {
	text := h.Kind + " · " + h.Source
	if h.Size > 0 {
		text += fmt.Sprintf(" · %.1f GiB", float64(h.Size)/(1<<30))
	}
	if h.Seeders != nil {
		text += fmt.Sprintf(" · %d seeders", *h.Seeders)
	}
	if h.Free {
		text += " · Freeleech"
	}
	return text
}
func suggestions(hits []MovieHit, key, empty string, offset int) (string, []dg.MessageComponent) {
	if len(hits) == 0 {
		return empty, nil
	}
	text := "**Sökresultat** · välj inom 5 minuter\n"
	var buttons []dg.MessageComponent
	for j, h := range hits[offset:min(len(hits), offset+4)] {
		i := offset + j
		text += fmt.Sprintf("\n**%d.** %s", i+1, h.Title+"\n"+hitDetails(h))
		if h.Note != "" {
			text += " · " + h.Note
		}
		buttons = append(buttons, button(key+":"+strconv.Itoa(i), "Välj "+strconv.Itoa(i+1), dg.PrimaryButton))
	}
	nav := []dg.MessageComponent{}
	if offset > 0 {
		nav = append(nav, button(key+":p"+strconv.Itoa(offset-4), "Föregående", dg.SecondaryButton))
	}
	if offset+4 < len(hits) {
		nav = append(nav, button(key+":p"+strconv.Itoa(offset+4), "Visa fler", dg.SecondaryButton))
	}
	nav = append(nav, button(key+":cancel", "Avbryt", dg.SecondaryButton))
	return text, append(row(buttons...), row(nav...)...)
}
func (b *bot) message(s *dg.Session, e *dg.MessageCreate) {
	m := e.Message
	if b.ctx.Err() != nil || !b.accepts(m) {
		return
	}
	q, kind := botQuery(m.Content)
	if q == "" || !b.reserve(m.Author.ID) {
		return
	}
	mu.Lock()
	if activeBot != b {
		mu.Unlock()
		return
	}
	mu.Unlock()
	reply := lookup(b.ctx, q, nil, true, 24, kind)
	hits := reply.Hits
	k := token()
	content, buttons := suggestions(hits, k, reply.Reason, 0)
	if b.ctx.Err() != nil {
		return
	}
	sent, err := s.ChannelMessageSendComplex(m.ChannelID, &dg.MessageSend{Content: content, Components: buttons, AllowedMentions: &dg.MessageAllowedMentions{}, Reference: m.SoftReference(), Flags: dg.MessageFlagsSuppressEmbeds})
	if err != nil {
		b.status("Kan inte svara · kontrollera Skicka meddelanden och Läs meddelandehistorik")
		return
	}
	if len(hits) > 0 {
		b.lock.Lock()
		b.tickets[k] = &ticket{m.Author.ID, m.GuildID, sent.ID, hits, now() + 300, -1}
		b.lock.Unlock()
	}
	b.status("Ansluten")
}

type decision struct {
	Page        []MovieHit
	Offset      int
	Hit         MovieHit
	Action, Key string
}

func (b *bot) take(custom, actor, guild, channel, message string) (decision, bool) {
	b.lock.Lock()
	defer b.lock.Unlock()
	parts := strings.Split(custom, ":")
	if len(parts) != 3 || parts[0] != "sund" || channel != b.cfg.Channel {
		return decision{}, false
	}
	k, op := parts[1], parts[2]
	r := b.tickets[k]
	if r == nil || r.Owner != actor || r.Guild != guild || r.Message != message || r.Until <= now() {
		return decision{}, false
	}
	if op == "cancel" {
		delete(b.tickets, k)
		return decision{Action: op}, true
	}
	if op == "yes" && r.Choice >= 0 {
		delete(b.tickets, k)
		return decision{Hit: r.Hits[r.Choice], Action: op, Key: k}, true
	}
	if strings.HasPrefix(op, "p") && r.Choice < 0 {
		offset, e := strconv.Atoi(op[1:])
		if e != nil || offset < 0 || offset >= len(r.Hits) || offset%4 != 0 {
			return decision{}, false
		}
		return decision{Page: r.Hits, Offset: offset, Action: "page", Key: k}, true
	}
	i, e := strconv.Atoi(op)
	if e != nil || i < 0 || i >= len(r.Hits) || r.Choice >= 0 {
		return decision{}, false
	}
	r.Choice = i
	return decision{Hit: r.Hits[i], Action: "choose", Key: k}, true
}
func (b *bot) click(s *dg.Session, e *dg.InteractionCreate) {
	i := e.Interaction
	if b.ctx.Err() != nil || i.Type != dg.InteractionMessageComponent || i.ChannelID != b.cfg.Channel || i.Member == nil || i.Member.User == nil || i.Message == nil {
		return
	}
	id := i.MessageComponentData().CustomID
	if !strings.HasPrefix(id, "sund:") {
		return
	}
	v, ok := b.take(id, i.Member.User.ID, i.GuildID, i.ChannelID, i.Message.ID)
	if !ok {
		s.InteractionRespond(i, &dg.InteractionResponse{Type: dg.InteractionResponseChannelMessageWithSource, Data: &dg.InteractionResponseData{Content: "Endast den som sökte kan välja. Sök igen om valet har gått ut eller redan använts.", Flags: dg.MessageFlagsEphemeral}})
		return
	}
	if s.InteractionRespond(i, &dg.InteractionResponse{Type: dg.InteractionResponseDeferredMessageUpdate}) != nil {
		return
	}
	edit := func(text string, components ...dg.MessageComponent) {
		if b.ctx.Err() != nil {
			return
		}
		if components == nil {
			components = []dg.MessageComponent{}
		}
		_, err := s.InteractionResponseEdit(i, &dg.WebhookEdit{Content: &text, Components: &components, AllowedMentions: &dg.MessageAllowedMentions{}})
		if err != nil {
			b.status("Kunde inte uppdatera svaret i Discord")
		}
	}
	if v.Action == "page" {
		text, parts := suggestions(v.Page, v.Key, "", v.Offset)
		edit(text, parts...)
		return
	}
	if v.Action == "cancel" {
		edit("Avbrutet. Ingen hämtning beställdes.")
		return
	}
	mu.Lock()
	if activeBot != b {
		mu.Unlock()
		return
	}
	x, reason := allowedMovie(v.Hit)
	if reason != "" {
		mu.Unlock()
		edit(reason)
		return
	}
	if v.Action == "choose" {
		target := x.Kind
		if x.Kind == "Film" && d.Config.Film == "" || x.Kind == "TV" && d.Config.TV == "" {
			target = "Gemensam mapp"
		}
		mu.Unlock()
		text := "**" + v.Hit.Title + "**\n" + hitDetails(v.Hit) + "\nMål · " + target
		if v.Hit.Note != "" {
			text += "\n" + v.Hit.Note
		}
		edit(text, row(button(v.Key+":yes", "Bekräfta hämtning", dg.SuccessButton), button(v.Key+":cancel", "Avbryt", dg.SecondaryButton))...)
		return
	}
	result := make(chan error, 1)
	logEvent("Discord", "Bekräftad · "+v.Hit.Title)
	enqueue(x, result)
	mu.Unlock()
	edit("Skickar till Transmission · " + v.Hit.Title)
	select {
	case <-b.ctx.Done():
		return
	case err := <-result:
		if err == nil {
			edit("**Tillagd i Transmission** · " + v.Hit.Title)
		} else if strings.Contains(err.Error(), "Tillagd pausad") {
			edit("Tillagd pausad. Kontrollera diskutrymmet i Sund.")
		} else {
			edit("Kunde inte bekräfta hämtningen. Kontrollera aktivitetsloggen i Sund.")
		}
	}
}
