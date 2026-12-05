package claude

import (
	"context"
	"fmt"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/drivstuen/kanbanify-api/model"
	"github.com/drivstuen/kanbanify-api/utils"
	"github.com/sirupsen/logrus"
)

type Claude struct {
	ApiKey string `yaml:"apiKey" validate:"required"`
}

func (c *Claude) ClassifyIssue(issue model.Issue) (variant string, err error) {
	client := anthropic.NewClient(option.WithAPIKey(c.ApiKey))

	prompt := fmt.Sprintf(`
Du er en klassifiseringsmotor for et Kanban-system. Du får en tittel og en beskrivelse av en oppgave.

Du skal kun returnere én av følgende kategorier, basert på innholdet:
- "bug"
- "chore"
- "task"

Regler:
- Returner bare én av de tre ordene nøyaktig, og ingenting annet.
- Ikke forklar svaret.
- Ikke bruk punktum eller ekstra tekst.

Oppgave:
Tittel: %s
Beskrivelse: %s
`, issue.Title, issue.Description)

	message, err := client.Messages.New(context.TODO(), anthropic.MessageNewParams{
		MaxTokens: 50,
		Messages: []anthropic.MessageParam{{
			Role:    anthropic.MessageParamRoleUser,
			Content: utils.MakeTextContent(prompt),
		}},
		Model: anthropic.ModelClaude3_5HaikuLatest,
	})

	if err != nil {
		err = fmt.Errorf("Failed to classify issue: %w", err)
		return
	}

	if message == nil {
		err = fmt.Errorf("No message returned from Claude")
		return
	}

	res := message.Content[0].Text

	logrus.Info("Claude response: ", res)

	switch res {
	case "bug":
		variant = "bug"
		return
	case "chore":
		variant = "chore"
		return
	case "task":
		variant = "task"
		return
	default:
		err = fmt.Errorf("Invalid response from Claude: %s", res)
		return
	}
}
