package email

import (
	"fmt"
	"html"
	"strings"
)

// Template represents structured content for transactional TyloSolution emails.
type Template struct {
	Category    string
	Heading     string
	Greeting    string
	Intro       string
	Details     [][2]string
	ActionLabel string
	ActionURL   string
	Note        string
}

// RenderTemplate produces both a clean plain-text email and a classic, sharp-edged HTML email.
func RenderTemplate(tpl Template) (string, string) {
	var text strings.Builder
	if tpl.Greeting != "" {
		text.WriteString(tpl.Greeting)
		text.WriteString("\n\n")
	}
	if tpl.Intro != "" {
		text.WriteString(tpl.Intro)
		text.WriteString("\n\n")
	}
	for _, row := range tpl.Details {
		if strings.TrimSpace(row[0]) != "" || strings.TrimSpace(row[1]) != "" {
			text.WriteString(fmt.Sprintf("%s: %s\n", row[0], row[1]))
		}
	}
	if len(tpl.Details) > 0 {
		text.WriteString("\n")
	}
	if tpl.ActionURL != "" {
		label := tpl.ActionLabel
		if label == "" {
			label = "Open Link"
		}
		text.WriteString(fmt.Sprintf("%s: %s\n\n", label, tpl.ActionURL))
	}
	if tpl.Note != "" {
		text.WriteString(tpl.Note)
		text.WriteString("\n\n")
	}
	text.WriteString("TyloSolution · Internship Management & Credential Verification Ecosystem")

	var rowsHTML strings.Builder
	for _, row := range tpl.Details {
		if strings.TrimSpace(row[0]) == "" && strings.TrimSpace(row[1]) == "" {
			continue
		}
		rowsHTML.WriteString(fmt.Sprintf(
			`<tr>
				<td style="padding:10px 14px;border-bottom:1px solid #E5E3DE;font-family:'Courier New',Courier,monospace;font-size:11px;text-transform:uppercase;letter-spacing:0.08em;color:#555555;width:38%%;vertical-align:top;">%s</td>
				<td style="padding:10px 14px;border-bottom:1px solid #E5E3DE;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;font-size:13px;font-weight:600;color:#0A0A0A;vertical-align:top;">%s</td>
			</tr>`,
			html.EscapeString(row[0]),
			html.EscapeString(row[1]),
		))
	}

	detailsBlock := ""
	if rowsHTML.Len() > 0 {
		detailsBlock = fmt.Sprintf(
			`<table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="margin:24px 0;border-collapse:collapse;border:1px solid #D6D3CD;border-radius:0px;background-color:#FAF9F7;">%s</table>`,
			rowsHTML.String(),
		)
	}

	actionBlock := ""
	if tpl.ActionURL != "" {
		label := tpl.ActionLabel
		if label == "" {
			label = "Continue"
		}
		escURL := html.EscapeString(tpl.ActionURL)
		actionBlock = fmt.Sprintf(
			`<div style="margin:28px 0 20px 0;">
				<a href="%s" style="display:inline-block;background-color:#0009F2;color:#FFFFFF;text-decoration:none;font-family:'Courier New',Courier,monospace;font-size:12px;font-weight:700;text-transform:uppercase;letter-spacing:0.1em;padding:13px 24px;border-radius:0px;border:1px solid #0009F2;">%s</a>
			</div>
			<p style="margin:0 0 18px 0;font-size:12px;line-height:1.5;color:#555555;word-break:break-all;">
				If the button does not open automatically, copy this link into your browser:<br/>
				<a href="%s" style="color:#0009F2;text-decoration:underline;">%s</a>
			</p>`,
			escURL,
			html.EscapeString(label),
			escURL,
			escURL,
		)
	}

	noteBlock := ""
	if tpl.Note != "" {
		noteBlock = fmt.Sprintf(
			`<div style="margin-top:20px;padding:12px 14px;border-left:3px solid #0A0A0A;background-color:#F4F3F0;font-size:12px;line-height:1.55;color:#333333;border-radius:0px;">%s</div>`,
			html.EscapeString(tpl.Note),
		)
	}

	category := strings.TrimSpace(tpl.Category)
	if category == "" {
		category = "Official Notice"
	}

	htmlBody := fmt.Sprintf(`<!doctype html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>%s</title>
</head>
<body style="margin:0;padding:0;background-color:#EEECE9;color:#0A0A0A;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif;">
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" style="background-color:#EEECE9;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="600" cellpadding="0" cellspacing="0" style="width:100%%;max-width:600px;background-color:#FFFFFF;border:1px solid #0A0A0A;border-top:4px solid #0009F2;border-radius:0px;border-collapse:collapse;">
          <tr>
            <td style="padding:22px 28px;border-bottom:1px solid #E5E3DE;">
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0">
                <tr>
                  <td style="font-size:20px;font-weight:700;letter-spacing:-0.02em;color:#0A0A0A;">TyloSolution</td>
                  <td align="right" style="font-family:'Courier New',Courier,monospace;font-size:10px;font-weight:700;text-transform:uppercase;letter-spacing:0.14em;color:#0009F2;">%s</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:32px 28px;">
              <h1 style="margin:0 0 18px 0;font-size:22px;line-height:1.25;font-weight:700;letter-spacing:-0.02em;color:#0A0A0A;">%s</h1>
              <p style="margin:0 0 14px 0;font-size:15px;line-height:1.6;font-weight:600;color:#0A0A0A;">%s</p>
              <p style="margin:0;font-size:14px;line-height:1.65;color:#2E2E2E;">%s</p>
              %s
              %s
              %s
            </td>
          </tr>
          <tr>
            <td style="padding:18px 28px;border-top:1px solid #E5E3DE;background-color:#FAF9F7;">
              <p style="margin:0 0 4px 0;font-family:'Courier New',Courier,monospace;font-size:10px;text-transform:uppercase;letter-spacing:0.12em;color:#555555;">
                TyloSolution · Internship Learning &amp; Credential Registry
              </p>
              <p style="margin:0;font-size:11px;line-height:1.5;color:#666666;">
                This is an automated institutional message. Please keep your verification links and reference IDs confidential.
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`,
		html.EscapeString(tpl.Heading),
		html.EscapeString(category),
		html.EscapeString(tpl.Heading),
		html.EscapeString(tpl.Greeting),
		html.EscapeString(tpl.Intro),
		detailsBlock,
		actionBlock,
		noteBlock,
	)

	return text.String(), htmlBody
}
