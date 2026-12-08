package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/linkbreakers-com/linkbreakers-cli/internal/api"
	"github.com/linkbreakers-com/linkbreakers-cli/internal/output"
	"github.com/spf13/cobra"
)

// stdinWait bounds how long shorten waits for piped text when none was given
// as an argument: agent shells keep a non-TTY stdin open with nothing in it.
const stdinWait = 10 * time.Second

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type shortenResult struct {
	Text    string `json:"text"`
	Skipped []struct {
		OriginalURL string `json:"originalUrl"`
		Reason      string `json:"reason"`
		Message     string `json:"message"`
	} `json:"skipped"`
}

func (a *app) newShortenCommand() *cobra.Command {
	var recipient, workflowFrom, domain, campaign string
	var tags []string
	var asJSON bool

	cmd := &cobra.Command{
		Use:   "shorten [text]",
		Short: "Shorten every link in a message, in one call",
		Long: "Replaces every http(s) address in a message (plain text, Markdown or HTML) with a short link and prints the message back.\n\n" +
			"The text is the argument, or what is piped to stdin (`-` waits for stdin however long it takes). " +
			"Punctuation after an address stays outside it, and the workspace's own short links are left as they are. " +
			"The same address with the same campaign reuses its link; with --recipient, each person gets links of their own, " +
			"and opening one identifies the visitor as that person. --workflow-from gives every new link a copy of a link's workflow " +
			"(forms, pages, conditions) that ends on its own address.\n\n" +
			"Up to 50 distinct addresses per call, 10 with --workflow-from. Each new link costs what creating a link costs; when credits run out, the links that fit are created " +
			"and the other addresses stay as they were. Addresses left as they were are listed on stderr, or in the JSON with --json.\n\n" +
			"API: POST /v1/links/shorten-text",
		Example: "" +
			"  echo \"Book here: https://example.com/booking\" | linkbreakers shorten\n" +
			"  linkbreakers shorten \"Your menu: https://example.com/menu\" --campaign spring-sms\n" +
			"  linkbreakers shorten --recipient jane@example.com --workflow-from <link id> < message.txt\n" +
			"  linkbreakers shorten --domain go.acme.com --json < email.html\n",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			body := map[string]any{}
			if recipient = strings.TrimSpace(recipient); recipient != "" {
				body["recipient"] = recipient
			}
			if campaign = strings.TrimSpace(campaign); campaign != "" {
				body["campaign"] = campaign
			}
			if len(tags) > 0 {
				body["tags"] = tags
			}
			if err := setWorkflowSource(body, strings.TrimSpace(workflowFrom)); err != nil {
				return err
			}

			text, err := shortenText(args)
			if err != nil {
				return err
			}
			body["text"] = text

			client, err := a.client(true)
			if err != nil {
				return err
			}
			ctx := cmd.Context()
			if domain = strings.TrimSpace(domain); domain != "" {
				id, err := customDomainID(ctx, client, domain)
				if err != nil {
					return err
				}
				body["customDomainId"] = id
			}

			payload, err := json.Marshal(body)
			if err != nil {
				return err
			}
			status, response, err := client.Do(ctx, http.MethodPost, "/v1/links/shorten-text", nil, nil, payload)
			if err != nil {
				return apiError(status, response, err)
			}
			if asJSON {
				return output.PrintBody(response)
			}
			var res shortenResult
			if err := json.Unmarshal(response, &res); err != nil {
				return fmt.Errorf("read the API's answer: %w", err)
			}
			for _, s := range res.Skipped {
				if s.Reason == "SHORTEN_TEXT_SKIP_REASON_ALREADY_SHORT" {
					continue
				}
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Not shortened: %s (%s)\n", s.OriginalURL, s.Message)
			}
			out := res.Text
			if len(args) == 1 && args[0] != "-" && !strings.HasSuffix(out, "\n") {
				out += "\n"
			}
			_, err = fmt.Fprint(os.Stdout, out)
			return err
		},
	}
	cmd.Flags().StringVar(&recipient, "recipient", "", "Who the message is for: an email, a phone number or your own id. They get links of their own, and opening one identifies the visitor as them.")
	cmd.Flags().StringVar(&workflowFrom, "workflow-from", "", "Give every new link a copy of this workflow: a link id, or @file.json holding what `linkbreakers workflow-steps export` printed.")
	cmd.Flags().StringVar(&domain, "domain", "", "Custom domain for the short links: its name (go.acme.com) or id. The workspace's default domain otherwise.")
	cmd.Flags().StringVar(&campaign, "campaign", "", "Campaign name, saved on the links and added as a tag. The same address in the same campaign reuses its link.")
	cmd.Flags().StringArrayVar(&tags, "tags", nil, "Tag the new links. Repeat for several.")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print the API's answer as JSON: the text, each address with its short link, and the addresses left as they were with the reason.")
	return cmd
}

// setWorkflowSource puts a link id, or an exported workflow read from a file,
// on the request.
func setWorkflowSource(body map[string]any, source string) error {
	switch {
	case source == "":
		return nil
	case uuidPattern.MatchString(source):
		body["workflowFromLinkId"] = source
		return nil
	case strings.HasPrefix(source, "@"):
		raw, err := os.ReadFile(strings.TrimPrefix(source, "@"))
		if err != nil {
			return fmt.Errorf("--workflow-from: %w", err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("--workflow-from: the file is not JSON: %w", err)
		}
		if inner, ok := doc["document"].(map[string]any); ok {
			doc = inner
		}
		body["workflow"] = doc
		return nil
	default:
		return fmt.Errorf("--workflow-from takes a link id (UUID) or @file.json with an exported workflow, not %q", source)
	}
}

// shortenText is the argument, or stdin when there is none or it is "-".
func shortenText(args []string) (string, error) {
	if len(args) == 1 && args[0] != "-" {
		if strings.TrimSpace(args[0]) == "" {
			return "", fmt.Errorf("no text to shorten")
		}
		return args[0], nil
	}
	if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		return "", fmt.Errorf("no text to shorten: pass it as an argument or pipe it, e.g. echo \"See https://example.com\" | linkbreakers shorten")
	}
	read := make(chan []byte, 1)
	failed := make(chan error, 1)
	go func() {
		raw, err := io.ReadAll(os.Stdin)
		if err != nil {
			failed <- err
			return
		}
		read <- raw
	}()
	var wait <-chan time.Time
	if len(args) == 0 {
		wait = time.After(stdinWait)
	}
	select {
	case raw := <-read:
		if strings.TrimSpace(string(raw)) == "" {
			return "", fmt.Errorf("no text to shorten: stdin was empty")
		}
		return string(raw), nil
	case err := <-failed:
		return "", fmt.Errorf("read stdin: %w", err)
	case <-wait:
		return "", fmt.Errorf("no text to shorten: nothing arrived on stdin in %s. Pass the text as an argument, or - to wait for stdin", stdinWait)
	}
}

// customDomainID takes an id as it is and looks a name up in the
// workspace's custom domains.
func customDomainID(ctx context.Context, client *api.Client, domain string) (string, error) {
	if uuidPattern.MatchString(domain) {
		return domain, nil
	}
	status, response, err := client.Do(ctx, http.MethodGet, "/v1/custom-domains", url.Values{"pageSize": {"100"}}, nil, nil)
	if err != nil {
		return "", apiError(status, response, err)
	}
	var list struct {
		CustomDomains []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"customDomains"`
	}
	if err := json.Unmarshal(response, &list); err != nil {
		return "", fmt.Errorf("read the custom domains: %w", err)
	}
	names := make([]string, 0, len(list.CustomDomains))
	for _, d := range list.CustomDomains {
		if strings.EqualFold(d.Name, domain) {
			return d.ID, nil
		}
		names = append(names, d.Name)
	}
	if len(names) == 0 {
		return "", fmt.Errorf("--domain %s: the workspace has no custom domain. Leave --domain out to use the default one", domain)
	}
	return "", fmt.Errorf("--domain %s is not a custom domain of the workspace. Its domains: %s", domain, strings.Join(names, ", "))
}
