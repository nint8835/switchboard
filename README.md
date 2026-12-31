# switchboard
Utility library for Discordgo providing streamlined interaction support

## Custom sessions

Handlers receive the event's `*discordgo.Session` by default. To pass your own
object as the first argument, wrap the handler when defining the command.

```go
type Client struct {
    Session *discordgo.Session
    Prefix  string
}
type EchoArgs struct {
    Text string `description:"Text to echo"`
}

func echo(c *Client, event *discordgo.InteractionCreate, args EchoArgs) {
    fmt.Println(c.Prefix, args.Text)
}

func echoCommand(client *Client) *switchboard.Command {
    return &switchboard.Command{
        Name:        "echo",
        Description: "Print a message",
        Handler:     switchboard.WithSession(client, echo),
    }
}
```

The same object is passed on every invocation. For a message command, use
`*discordgo.Message` as the third argument. Other commands can keep their
original handlers on the same switchboard.
