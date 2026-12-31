package switchboard_test

import (
	"testing"

	"github.com/bwmarrin/discordgo"

	"pkg.nit.so/switchboard"
)

func TestWithSessionSlashCommand(t *testing.T) {
	type client struct{ Name string }
	type args struct {
		Text string `description:"Text to echo"`
	}

	custom := &client{Name: "custom"}
	event := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Type: discordgo.InteractionApplicationCommand,
		Data: discordgo.ApplicationCommandInteractionData{
			Name: "echo",
			Options: []*discordgo.ApplicationCommandInteractionDataOption{
				{Name: "text", Type: discordgo.ApplicationCommandOptionString, Value: "hello"},
			},
		},
	}}

	called := false
	cmd := &switchboard.Command{
		Name: "echo",
		Handler: switchboard.WithSession(custom, func(c *client, i *discordgo.InteractionCreate, a args) {
			called = true
			if c != custom || i != event || a.Text != "hello" {
				t.Error("unexpected session, interaction or slash arguments")
			}
		}),
	}
	registered, err := cmd.ToDiscordCommand()
	if err != nil {
		t.Fatal(err)
	}
	if len(registered.Options) != 1 || registered.Options[0].Name != "text" {
		t.Fatalf("unexpected command options: %v", registered.Options)
	}
	var board switchboard.Switchboard
	if err := board.AddCommand(cmd); err != nil {
		t.Fatal(err)
	}
	board.HandleInteractionCreate(&discordgo.Session{}, event)
	if !called {
		t.Error("handler not called")
	}
}

func TestWithSessionMessageCommand(t *testing.T) {
	msg := &discordgo.Message{ID: "1"}
	event := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		Type:    discordgo.InteractionApplicationCommand,
		GuildID: "guild",
		Data: discordgo.ApplicationCommandInteractionData{
			Name:     "quote",
			TargetID: msg.ID,
			Resolved: &discordgo.ApplicationCommandInteractionDataResolved{
				Messages: map[string]*discordgo.Message{msg.ID: msg},
			},
		},
	}}

	called := false
	handler := func(s string, i *discordgo.InteractionCreate, m *discordgo.Message) {
		called = true
		if s != "custom" || i != event || m != msg || m.GuildID != event.GuildID {
			t.Error("unexpected session, interaction or message")
		}
	}
	cmd := &switchboard.Command{
		Name:    "quote",
		Type:    switchboard.MessageCommand,
		Handler: switchboard.WithSession("custom", handler),
	}
	if _, err := cmd.ToDiscordCommand(); err != nil {
		t.Fatal(err)
	}
	var board switchboard.Switchboard
	if err := board.AddCommand(cmd); err != nil {
		t.Fatal(err)
	}
	board.HandleInteractionCreate(&discordgo.Session{}, event)
	if !called {
		t.Error("handler not called")
	}
}
