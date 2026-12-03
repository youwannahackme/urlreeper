package runner

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/logrusorgru/aurora"
	"github.com/projectdiscovery/gologger"
)

var banner = (`
██╗   ██╗██████╗ ██╗     ██████╗ ███████╗███████╗██████╗ ███████╗██████╗ 
██║   ██║██╔══██╗██║     ██╔══██╗██╔════╝██╔════╝██╔══██╗██╔════╝██╔══██╗
██║   ██║██████╔╝██║     ██████╔╝█████╗  █████╗  ██████╔╝█████╗  ██████╔╝
██║   ██║██╔══██╗██║     ██╔══██╗██╔══╝  ██╔══╝  ██╔═══╝ ██╔══╝  ██╔══██╗
╚██████╔╝██║  ██║███████╗██║  ██║███████╗███████╗██║     ███████╗██║  ██║
 ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚══════╝╚═╝     ╚══════╝╚═╝  ╚═╝
`)

var version = "v1.7.0"

// ShowBanner displays the urlreeper banner to the user in purple.
func ShowBanner() {
	showBanner()
}

// showBanner is used to show the banner to the user
func showBanner() {
	noColor := os.Getenv("NO_COLOR") != ""
	if !noColor {
		for _, arg := range os.Args {
			if arg == "-nc" || arg == "--nc" || arg == "-no-color" || arg == "--no-color" {
				noColor = true
				break
			}
		}
	}

	au := aurora.NewAurora(!noColor)
	purpleBanner := au.Index(135, banner).Bold().String()
	purpleAuthor := au.Index(141, "github.com/youwannahackme").String()
	purpleWhoami := au.Index(141, "Author: whoami_404").String()

	gologger.Print().Msgf("%s\n", purpleBanner)
	gologger.Print().Msgf("\t\t%s\n", purpleAuthor)
	gologger.Print().Msgf("\t\t%s\n\n", purpleWhoami)
}

// GetUpdateCallback returns a callback function that checks GitHub for newer urlreeper releases
func GetUpdateCallback() func() {
	return func() {
		showBanner()
		client := &http.Client{Timeout: 8 * time.Second}
		req, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/youwannahackme/urlreeper/releases/latest", nil)
		if err != nil {
			gologger.Error().Msgf("Could not check for updates: %v", err)
			return
		}
		req.Header.Set("User-Agent", "urlreeper/"+version)
		resp, err := client.Do(req)
		if err != nil {
			gologger.Warning().Msgf("Could not reach GitHub releases: %v", err)
			gologger.Info().Msg("To update manually run: GOPROXY=direct go install -v github.com/youwannahackme/urlreeper/cmd/urlreeper@latest")
			return
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode == http.StatusOK {
			var release struct {
				TagName string `json:"tag_name"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&release); err == nil && release.TagName != "" {
				if strings.EqualFold(release.TagName, version) {
					gologger.Info().Msgf("urlreeper %s is already up to date.", version)
					return
				}
				gologger.Info().Msgf("New version available: %s (current: %s)", release.TagName, version)
				gologger.Info().Msg("Update with: GOPROXY=direct go install -v github.com/youwannahackme/urlreeper/cmd/urlreeper@latest")
				return
			}
		}
		gologger.Info().Msgf("Current version: %s", version)
		gologger.Info().Msg("To install the latest commit run: GOPROXY=direct go install -v github.com/youwannahackme/urlreeper/cmd/urlreeper@latest")
	}
}
