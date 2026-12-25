package cmd

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "tkngate",
	Short:   "Share AI tokens and block agents that go too far",
	Version: Version,
	Long: `TknGate sits between your AI agents and providers like OpenAI.
Share spare tokens with other people, and block agents that overspend or break your rules.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	// Allow starting with a double-click on Windows: it opens the menu
	cobra.MousetrapHelpText = ""
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// ── GLOBAL THEME (TrueColor RGB) ──
var (
	Gold   = pterm.NewRGBStyle(pterm.NewRGB(184, 151, 82)).Sprint // #b89752 warm amber gold
	Forest = pterm.NewRGBStyle(pterm.NewRGB(22, 43, 29)).Sprint   // #162b1d dark forest green
	Parch  = pterm.NewRGBStyle(pterm.NewRGB(244, 236, 216)).Sprint // #f4ecd8 parchment
)

func init() {
	// Attempt to load .env file if it exists, so TKNGATE_MASTER_KEY is available
	_ = godotenv.Load()

	// ── Marketing Page Colors ──────────────────────────────────────────────────
	// bg-[#162b1d] = dark forest green  (text/borders on marketing page)
	// #b89752      = warm amber gold    (accent color on marketing page)
	// #f4ecd8      = parchment          (background on marketing page)
	cssForest := pterm.NewRGB(22, 43, 29)       // #162b1d
	cssGold := pterm.NewRGB(184, 151, 82)       // #b89752
	cssParchment := pterm.NewRGB(244, 236, 216) // #f4ecd8

	// Wire pterm global sprint helpers to exact CSS hex values
	pterm.Yellow = cssGold.Sprint
	pterm.LightYellow = cssGold.Sprint
	pterm.Green = cssForest.Sprint
	pterm.LightGreen = cssForest.Sprint
	pterm.Gray = cssParchment.Sprint

	// Wire theme styles — spinners, tables, boxes, etc.
	pterm.ThemeDefault.PrimaryStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.SecondaryStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.DefaultText = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.HighlightStyle = *pterm.NewStyle(pterm.Bold, pterm.FgYellow)
	pterm.ThemeDefault.InfoMessageStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.InfoPrefixStyle = *pterm.NewStyle(pterm.FgBlack, pterm.BgYellow)
	pterm.ThemeDefault.SuccessMessageStyle = *pterm.NewStyle(pterm.FgGreen)
	pterm.ThemeDefault.SuccessPrefixStyle = *pterm.NewStyle(pterm.FgBlack, pterm.BgGreen)
	pterm.ThemeDefault.WarningMessageStyle = *pterm.NewStyle(pterm.FgLightRed)
	pterm.ThemeDefault.WarningPrefixStyle = *pterm.NewStyle(pterm.FgBlack, pterm.BgLightRed)
	pterm.ThemeDefault.ErrorMessageStyle = *pterm.NewStyle(pterm.FgLightRed)
	pterm.ThemeDefault.ErrorPrefixStyle = *pterm.NewStyle(pterm.FgBlack, pterm.BgLightRed)
	pterm.ThemeDefault.SpinnerStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.SpinnerTextStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.TableHeaderStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.TableSeparatorStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.BoxStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.BoxTextStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.LetterStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.TreeStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.TreeTextStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.BulletListTextStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.BulletListBulletStyle = *pterm.NewStyle(pterm.FgYellow)
	pterm.ThemeDefault.Checkmark = pterm.Checkmark{
		Checked:   cssGold.Sprint("✓"),
		Unchecked: pterm.Red("✗"),
	}

	// ── Startup Banner ─────────────────────────────────────────────────────────
	rootCmd.Run = func(cmd *cobra.Command, args []string) {
		fmt.Println()

		// ── Logo: TKN in gold, GATE in forest green ──
		// Split into two separate art arrays so each half gets its own true RGB color
		tknArt := []string{
			"████████ ██   ██ ███    ██",
			"   ██    ██  ██  ████   ██",
			"   ██    █████   ██ ██  ██",
			"   ██    ██  ██  ██  ██ ██",
			"   ██    ██   ██ ██   ████",
		}
		gateArt := []string{
			"  ██████   █████  ████████ ███████ ",
			" ██       ██   ██    ██    ██      ",
			" ██   ███ ███████    ██    █████   ",
			" ██    ██ ██   ██    ██    ██      ",
			"  ██████  ██   ██    ██    ███████ ",
		}
		for i := range tknArt {
			fmt.Printf("%s%s\n", Gold(tknArt[i]), Forest(gateArt[i]))
		}
		fmt.Println()

		// ── Info box ──
		fmt.Println(Gold("┌────────────────────────────────────────────────────────┐"))
		fmt.Println(Gold("│") + "  Share AI tokens. Block agents that go too far.        " + Gold("│"))
		fmt.Println(Gold("│") + "  " + Parch("Runs on your own machine. Free and open source.") + "       " + Gold("│"))
		fmt.Println(Gold("└────────────────────────────────────────────────────────┘"))
		fmt.Println()

		// ── Main Menu ──
		menuOptions := []string{
			"serve  (Start Proxy Server)",
			"org    (Manage Organizations)",
			"auth   (Manage Virtual Keys)",
			"budget (Check Budget Status)",
			"cache  (Semantic Cache Status)",
			"waf    (AI Firewall)",
			"providers (Upstream Health)",
			"monitor(Live Traffic TUI)",
			"config (Configure Tkngate)",
			"pool   (Shared Tokens)",
			"peers  (Connected People)",
			"demo   (Simulate Live Traffic)",
			"exit   (Close)",
		}

		// Helper to create a fresh RGB menu (prevents pterm internal index panics)
		createMenu := func(title string, opts []string) string {
			colOpts := make([]string, len(opts))
			for i, o := range opts {
				colOpts[i] = Gold(o)
			}
			sel := pterm.DefaultInteractiveSelect
			sel.TextStyle = pterm.NewStyle()
			sel.SelectorStyle = pterm.NewStyle()
			sel.OptionStyle = pterm.NewStyle()
			sel.Selector = Forest(">")
			sel.Filter = false
			sel.DefaultText = Gold(title)
			sel.Options = colOpts

			res, _ := sel.Show()
			fmt.Println()
			return pterm.RemoveColorFromString(res)
		}

		for {
			selectedOption := createMenu("What would you like to do?", menuOptions)
			switch selectedOption {
			case "serve  (Start Proxy Server)":
				serveCmd.Run(serveCmd, []string{})
				return
			case "auth   (Manage Virtual Keys)":
				manageOpts := []string{"List Keys", "Issue New Key", "Revoke Key", "Back"}
				action := createMenu("Virtual Keys", manageOpts)

				switch action {
				case "List Keys":
					listCmd.Run(listCmd, []string{})
				case "Issue New Key":
					name, _ := pterm.DefaultInteractiveTextInput.Show("Enter name for the new key (e.g. Agent-1)")
					if name != "" {
						limitStr, _ := pterm.DefaultInteractiveTextInput.Show("Enter USD budget limit (e.g. 10.50)")
						var limit float64 = 10.0
						if limitStr != "" {
							_, err := fmt.Sscanf(limitStr, "%f", &limit)
							if err != nil {
								pterm.Error.Println("Invalid budget limit entered. Using default of $10.00")
								limit = 10.0
							}
						}
						
						orgStr, _ := pterm.DefaultInteractiveTextInput.Show("Enter Org ID (leave blank for Global)")
						var orgID int = 0
						if orgStr != "" {
							fmt.Sscanf(orgStr, "%d", &orgID)
						}

						providers, _ := pterm.DefaultInteractiveTextInput.Show("Allowed Providers (leave blank for All)")

						virtualKeyName = name
						virtualKeyLimit = limit
						virtualKeyOrgID = orgID
						virtualKeyProviders = providers
						generateCmd.Run(generateCmd, []string{})
					}
				case "Revoke Key":
					if revokeName, _ := pterm.DefaultInteractiveTextInput.Show("Enter Key Name to revoke"); revokeName != "" {
						virtualKeyName = revokeName
						revokeCmd.Run(revokeCmd, []string{})
					}
				}
			case "org    (Manage Organizations)":
				orgOpts := []string{"List Organizations", "Create Organization", "Back"}
				orgAction := createMenu("Organizations", orgOpts)

				switch orgAction {
				case "List Organizations":
					orgListCmd.Run(orgListCmd, []string{})
				case "Create Organization":
					name, _ := pterm.DefaultInteractiveTextInput.Show("Enter Organization Name")
					if name != "" {
						limitStr, _ := pterm.DefaultInteractiveTextInput.Show("Enter USD Budget Limit")
						var limit float64 = 100.0
						if limitStr != "" {
							fmt.Sscanf(limitStr, "%f", &limit)
						}
						orgName = name
						orgLimit = limit
						orgCreateCmd.Run(orgCreateCmd, []string{})
					}
				}
			case "budget (Check Budget Status)":
				budgetOpts := []string{"View Ledger Status", "Reset Ledger", "Back"}
				budgetAction := createMenu("Budget Ledger", budgetOpts)

				switch budgetAction {
				case "View Ledger Status":
					statusCmd.Run(statusCmd, []string{})
				case "Reset Ledger":
					resetCmd.Run(resetCmd, []string{})
				}
			case "cache  (Semantic Cache Status)":
				cacheOpts := []string{"View Status", "Clear Cache", "Back"}
				cacheAction := createMenu("Semantic Cache", cacheOpts)

				switch cacheAction {
				case "View Status":
					cacheStatusCmd.Run(cacheStatusCmd, []string{})
				case "Clear Cache":
					cacheClearCmd.Run(cacheClearCmd, []string{})
				}
			case "waf    (AI Firewall)":
				wafOpts := []string{"View WAF Status", "List WAF Rules", "Back"}
				wafAction := createMenu("AI Firewall", wafOpts)

				switch wafAction {
				case "View WAF Status":
					wafStatusCmd.Run(wafStatusCmd, []string{})
				case "List WAF Rules":
					wafRulesCmd.Run(wafRulesCmd, []string{})
				}
			case "config (Configure Tkngate)":
				configOpts := []string{"Show Config", "Validate Config", "Generate Master Key", "Back"}
				configAction := createMenu("Configuration", configOpts)

				switch configAction {
				case "Show Config":
					showCmd.Run(showCmd, []string{})
				case "Validate Config":
					validateCmd.Run(validateCmd, []string{})
				case "Generate Master Key":
					generateKeyCmd.Run(generateKeyCmd, []string{})
				}
			case "pool   (Shared Tokens)":
				poolOpts := []string{"View Pool Status", "Donate API Key", "Back"}
				poolAction := createMenu("P2P Token Mesh", poolOpts)

				switch poolAction {
				case "View Pool Status":
					poolStatusCmd.RunE(poolStatusCmd, []string{})
				case "Donate API Key":
					provOpts := []string{"openai", "anthropic", "deepseek", "mistral", "groq", "ollama"}
					provider := createMenu("Select Provider", provOpts)
					
					limitStr, _ := pterm.DefaultInteractiveTextInput.Show("Enter TPM Quota limit (e.g. 100000)")
					var limit int = 100000
					if limitStr != "" {
						_, err := fmt.Sscanf(limitStr, "%d", &limit)
						if err != nil {
							pterm.Error.Println("Invalid limit entered. Using default of 100,000")
							limit = 100000
						}
					}
					
					poolProvider = provider
					poolLimit = limit
					donateCmd.RunE(donateCmd, []string{})
				}
			case "peers  (Connected People)":
				listPeersCmd.Run(listPeersCmd, []string{})
			case "providers (Upstream Health)":
				providerOpts := []string{"List Providers", "Test All Providers", "Back"}
				provAction := createMenu("Upstream Providers", providerOpts)

				switch provAction {
				case "List Providers":
					providersListCmd.Run(providersListCmd, []string{})
				case "Test All Providers":
					providersTestCmd.Run(providersTestCmd, []string{})
				}
			case "monitor(Live Traffic TUI)":
				monitorCmd.Run(monitorCmd, []string{})
			case "demo   (Simulate Live Traffic)":
				demoMode = true
				serveCmd.Run(serveCmd, []string{})
				return
			case "exit   (Close)":
				os.Exit(0)
			default:
				if selectedOption == "" {
					os.Exit(0)
				}
			}
		}
	}
}
