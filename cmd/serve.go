package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"
	"tkngate/internal/api"
	"tkngate/internal/budget"
	"tkngate/internal/cache"
	"tkngate/internal/cluster"
	"tkngate/internal/config"
	"tkngate/internal/limiter"
	"tkngate/internal/logging"
	"tkngate/internal/mesh"
	"tkngate/internal/p2p"
	"tkngate/internal/pool"
	"tkngate/internal/proxy"
	"tkngate/internal/telemetry"
	"tkngate/internal/waf"
	"tkngate/internal/zkp"

	"github.com/pterm/pterm"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var demoMode bool

// StarterConfig is written as tkngate.yaml when "serve" finds no settings file.
var StarterConfig []byte

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Starts the reverse proxy daemon",
	Run: func(cmd *cobra.Command, args []string) {
		// Init logger
		logging.InitLogger()

		// Silent brutalist startup for serve command
		fmt.Println()

		firstStart := false
		if !demoMode && !config.FileExists() {
			if err := os.WriteFile("tkngate.yaml", StarterConfig, 0600); err != nil {
				pterm.Warning.Println("Could not create tkngate.yaml, using default settings:", err)
			} else {
				firstStart = true
			}
		}

		spinner, _ := pterm.DefaultSpinner.Start("Loading configuration...")
		if err := config.LoadConfig(); err != nil {
			spinner.Fail("Failed to load config: ", err.Error())
			logging.Logger.Error("failed to load config", "error", err)
			os.Exit(1)
		}
		spinner.Success("Configuration loaded")

		spinner, _ = pterm.DefaultSpinner.Start("Initializing budget ledger...")
		if demoMode {
			budget.DatabaseName = "budget_demo.db"
			
			// Sandbox the demo server to avoid colliding with the real server
			config.Cfg.Server.Port = 8477
			config.Cfg.Telemetry.Port = 8478
			config.Cfg.Telemetry.Enabled = true // the dashboard is the point of the demo
			
			// Disable P2P networking to prevent demo nodes from polluting the global mesh
			config.Cfg.P2P.Enabled = false
		}
		if err := budget.InitLedger(); err != nil {
			spinner.Fail("Failed to init ledger: ", err.Error())
			logging.Logger.Error("failed to init ledger", "error", err)
			os.Exit(1)
		}
		spinner.Success("Ledger & Budget Guard active")

		spinner, _ = pterm.DefaultSpinner.Start("Initializing WAF (Web Application Firewall)...")
		waf.InitWAF()
		if config.Cfg.WAF.Enabled {
			spinner.Success("WAF Engine active")
		} else {
			spinner.Warning("WAF Engine disabled")
		}

		if err := ensureCryptoInitialized(); err != nil {
			pterm.Error.Println("Crypto engine failed to initialise:", err.Error())
			logging.Logger.Error("FATAL: crypto engine failed to initialise", "error", err)
			os.Exit(1)
		}

		if config.Cfg.Cluster.Enabled {
			spinner, _ = pterm.DefaultSpinner.Start("Initializing Cluster Mode orchestration...")
			if err := cluster.InitCluster(); err != nil {
				spinner.Fail("Failed to init cluster: ", err.Error())
				logging.Logger.Error("FATAL: failed to init cluster", "error", err)
				os.Exit(1)
			}
			spinner.Success("Cluster Mode active")
		}

		spinner, _ = pterm.DefaultSpinner.Start("Initializing DRR mesh pool...")
		pool.InitDRR()
		spinner.Success("DRR Mesh Pool active")

		telemetry.InitAuditShipper()

		if config.Cfg.Mesh.ReputationEnabled {
			spinner, _ = pterm.DefaultSpinner.Start("Initializing Stake-and-Slash Reputation Engine...")
			if err := mesh.InitReputation(budget.GlobalLedger.DB()); err != nil {
				spinner.Fail("Failed to init reputation: ", err.Error())
				logging.Logger.Error("failed to init reputation engine", "error", err)
				os.Exit(1)
			}
			spinner.Success("Reputation Engine active")
		} else {
			pterm.Info.Println("Reputation Engine disabled")
		}

		if config.Cfg.P2P.Enabled {
			spinner, _ = pterm.DefaultSpinner.Start("Bootstrapping Global P2P Mesh Network...")
			
			if err := p2p.LoadOrGenerateIdentity(); err != nil {
				spinner.Fail("Failed to load P2P identity: ", err.Error())
				os.Exit(1)
			}

			// Must be passed background context for long running node
			ctx := context.Background()

			if err := p2p.InitHost(ctx); err != nil {
				spinner.Fail("Failed to init P2P host: ", err.Error())
				os.Exit(1)
			}

			if err := p2p.InitProtocols(); err != nil {
				spinner.Fail("Failed to init P2P protocols: ", err.Error())
				os.Exit(1)
			}

			if err := p2p.InitGossip(ctx); err != nil {
				spinner.Fail("Failed to join P2P GossipSub topics: ", err.Error())
				os.Exit(1)
			}

			// Hook reputation updates to P2P gossip
			if mesh.GlobalReputation != nil {
				mesh.GlobalReputation.OnReputationChange = func(nodeID string, change float64, reason string) {
					p2p.BroadcastReputationUpdate(ctx, nodeID, change, reason)
				}
			}

			spinner.Success("P2P token sharing is on")
			if config.Cfg.Mesh.StrictZKPMode {
				pterm.Warning.Println("mesh.strict_zkp_mode is on: nodes cannot verify each other's proofs yet, so token sharing between nodes will fail. Turn it off to share.")
			}
		} else {
			pterm.Info.Println("Global P2P Mesh Network disabled")
		}

		if config.Cfg.Mesh.StrictZKPMode {
			spinner, _ = pterm.DefaultSpinner.Start("Compiling ZK-SNARK circuit (Groth16)...")
			if err := zkp.Setup(); err != nil {
				spinner.Fail("Failed to compile ZKP circuit: ", err.Error())
				logging.Logger.Error("failed to init ZKP engine", "error", err)
				os.Exit(1)
			}
			spinner.Success("ZK-SNARK Engine active (Groth16 BN254)")
		} else {
			pterm.Info.Println("ZK-SNARK Engine disabled (enable with mesh.strict_zkp_mode)")
		}

		limiter.GlobalManager.StartCleanup()
		if config.Cfg.RateLimit.Enabled {
			pterm.Success.Printf("Rate Limiter active (%d req/min)\n", config.Cfg.RateLimit.RequestsPerMinute)
		} else {
			pterm.Info.Println("Rate Limiter disabled")
		}

		if config.Cfg.Cache.Enabled {
			cache.InitCache(config.Cfg.Cache.MaxEntries, config.Cfg.Cache.TTLSeconds, config.Cfg.Cache.RedisURI)
			pterm.Success.Printf("Semantic Cache active (Max: %d entries)\n", config.Cfg.Cache.MaxEntries)
		} else {
			pterm.Info.Println("Semantic Cache disabled")
		}

		if config.Cfg.Telemetry.Enabled {
			go func() {
				if err := api.StartTelemetryServer(config.Cfg.Telemetry.Host, config.Cfg.Telemetry.Port); err != nil && err != http.ErrServerClosed {
					logging.Logger.Error("Telemetry API server error", "error", err)
				}
			}()
			pterm.Success.Printf("Telemetry API active on port %d\n", config.Cfg.Telemetry.Port)
		}

		if err := telemetry.InitOTEL(context.Background()); err != nil {
			logging.Logger.Error("failed to init OpenTelemetry", "error", err)
		} else if config.Cfg.OTEL.Enabled {
			pterm.Success.Println("OpenTelemetry Tracing active")
			defer func() {
				if telemetry.TracerProvider != nil {
					telemetry.TracerProvider.Shutdown(context.Background())
				}
			}()
		}

		spinner, _ = pterm.DefaultSpinner.Start("Starting proxy server...")
		p, err := proxy.NewProxy()
		if err != nil {
			spinner.Fail("Failed to create proxy: ", err.Error())
			logging.Logger.Error("failed to create proxy", "error", err)
			os.Exit(1)
		}
		spinner.Success("Proxy engine ready")

		if config.Cfg.Server.AllowAnonymous {
			pterm.Warning.Println("server.allow_anonymous is on: anyone who can reach the proxy can spend your provider credits")
		}

		addr := fmt.Sprintf("%s:%d", config.Cfg.Server.Host, config.Cfg.Server.Port)

		fmt.Println()

		fmt.Println(Gold("----------------------------------------------------"))
		fmt.Println(Gold(fmt.Sprintf("> DAEMON %s ONLINE", rootCmd.Version)))
		
		highlight := pterm.NewRGBStyle(pterm.NewRGB(22, 43, 29), pterm.NewRGB(184, 151, 82)).Sprint
		fmt.Printf("%s %s\n", Gold("PROXY ->"), highlight("http://"+addr))
		if config.Cfg.Telemetry.Enabled {
			fmt.Printf("%s %s\n", Gold("DASHBOARD ->"), highlight(fmt.Sprintf("http://%s:%d", config.Cfg.Telemetry.Host, config.Cfg.Telemetry.Port)))
		}
		fmt.Println()
		fmt.Println(Gold("■ ENGINE ONLINE. READY FOR REQUESTS."))
		if firstStart {
			fmt.Println()
			pterm.Info.Println("Created tkngate.yaml in this folder. Next: open the dashboard, sign in with your master key and add a provider key.")
		}

		logging.Logger.Info("proxy engine online", "address", addr)

		var handler http.Handler = p
		if config.Cfg.OTEL.Enabled {
			handler = otelhttp.NewHandler(p, "tkngate-proxy")
		}

		server := &http.Server{
			Addr:    addr,
			Handler: handler,
		}

		go func() {
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logging.Logger.Error("server error", "error", err)
				os.Exit(1)
			}
		}()

		// Launch demo traffic generator if --demo flag is set
		if demoMode {
			go runDemoTraffic()
		}

		// Graceful shutdown
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt)
		<-quit
		pterm.Info.Println("\nShutting down server...")
		logging.Logger.Info("shutting down server...")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logging.Logger.Error("Server forced to shutdown", "error", err)
		}
	},
}

func init() {
	serveCmd.Flags().BoolVar(&demoMode, "demo", false, "Start the demo traffic generator alongside the proxy server")
	rootCmd.AddCommand(serveCmd)
}

// runDemoTraffic injects simulated traffic into the live budget.db so the dashboard shows activity.
func runDemoTraffic() {
	db := budget.GlobalLedger.DB()
	GenerateDemoTraffic(db, false)
}
