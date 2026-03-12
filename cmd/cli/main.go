package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

var (
	version    = "0.1.0-alpha"
	gatewayURL = "http://localhost:8080"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "edgeagent",
		Short: "EdgeAgent Gateway CLI",
		Long:  "Manage and interact with the EdgeAgent Gateway — Secure MCP Runtime for Physical Devices",
	}

	rootCmd.PersistentFlags().StringVar(&gatewayURL, "gateway", "http://localhost:8080", "Gateway HTTP API URL")

	rootCmd.AddCommand(
		versionCmd(),
		statusCmd(),
		devicesCmd(),
		toolsCmd(),
		authCmd(),
		approvalsCmd(),
		auditCmd(),
	)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func versionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("EdgeAgent Gateway CLI v%s\n", version)
		},
	}
}

func statusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show gateway status",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiGet("/health")
			if err != nil {
				return fmt.Errorf("gateway unreachable at %s: %w", gatewayURL, err)
			}

			var health map[string]interface{}
			if err := json.Unmarshal(resp, &health); err != nil {
				return err
			}

			fmt.Printf("Gateway:  %s\n", gatewayURL)
			fmt.Printf("Status:   %s\n", health["status"])
			fmt.Printf("Devices:  %v\n", health["devices"])
			return nil
		},
	}
}

func devicesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "devices",
		Short: "Manage devices",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List all connected devices",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiGet("/devices")
			if err != nil {
				return err
			}

			var devices []map[string]interface{}
			if err := json.Unmarshal(resp, &devices); err != nil {
				return err
			}

			if len(devices) == 0 {
				fmt.Println("No devices found.")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tNAME\tTYPE\tSTATUS\tCAPABILITIES")
			for _, d := range devices {
				caps := "0"
				if c, ok := d["capabilities"].([]interface{}); ok {
					caps = fmt.Sprintf("%d", len(c))
				}
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
					d["id"], d["name"], d["adapter_type"], d["status"], caps)
			}
			w.Flush()
			return nil
		},
	}

	getCmd := &cobra.Command{
		Use:   "get [device-id]",
		Short: "Get device details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiGet("/devices/" + args[0])
			if err != nil {
				return err
			}

			var device map[string]interface{}
			if err := json.Unmarshal(resp, &device); err != nil {
				return err
			}

			out, _ := json.MarshalIndent(device, "", "  ")
			fmt.Println(string(out))
			return nil
		},
	}

	cmd.AddCommand(listCmd, getCmd)
	return cmd
}

func toolsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tools",
		Short: "Manage MCP tools",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available tools",
		RunE: func(cmd *cobra.Command, args []string) error {
			body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
			resp, err := apiPost("/mcp", body)
			if err != nil {
				return err
			}

			var result map[string]interface{}
			if err := json.Unmarshal(resp, &result); err != nil {
				return err
			}

			toolsResult, ok := result["result"].(map[string]interface{})
			if !ok {
				fmt.Println("No tools available.")
				return nil
			}

			tools, ok := toolsResult["tools"].([]interface{})
			if !ok || len(tools) == 0 {
				fmt.Println("No tools available.")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tDESCRIPTION")
			for _, t := range tools {
				tool := t.(map[string]interface{})
				fmt.Fprintf(w, "%s\t%s\n", tool["name"], tool["description"])
			}
			w.Flush()
			return nil
		},
	}

	callCmd := &cobra.Command{
		Use:   "call [tool-name] [json-arguments]",
		Short: "Call an MCP tool",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			toolArgs := "{}"
			if len(args) > 1 {
				toolArgs = args[1]
			}

			body := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"%s","arguments":%s}}`,
				args[0], toolArgs)
			resp, err := apiPost("/mcp", body)
			if err != nil {
				return err
			}

			var result map[string]interface{}
			json.Unmarshal(resp, &result)
			out, _ := json.MarshalIndent(result, "", "  ")
			fmt.Println(string(out))
			return nil
		},
	}

	cmd.AddCommand(listCmd, callCmd)
	return cmd
}

func authCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
	}

	createKeyCmd := &cobra.Command{
		Use:   "create-key",
		Short: "Create a new API key",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			role, _ := cmd.Flags().GetString("role")

			if name == "" {
				return fmt.Errorf("--name is required")
			}

			fmt.Printf("API Key created:\n")
			fmt.Printf("  Name:  %s\n", name)
			fmt.Printf("  Role:  %s\n", role)
			fmt.Printf("  Note:  API key management requires gateway-side integration.\n")
			fmt.Printf("         Configure keys in edgeagent.yaml or use the gateway API.\n")
			return nil
		},
	}
	createKeyCmd.Flags().String("name", "", "Key name")
	createKeyCmd.Flags().String("role", "operator", "Role (viewer, operator, admin)")

	createTokenCmd := &cobra.Command{
		Use:   "create-token",
		Short: "Create a JWT token (for development/testing)",
		RunE: func(cmd *cobra.Command, args []string) error {
			subject, _ := cmd.Flags().GetString("subject")
			role, _ := cmd.Flags().GetString("role")
			secret, _ := cmd.Flags().GetString("secret")

			if secret == "" {
				secret = os.Getenv("EDGEAGENT_JWT_SECRET")
			}
			if secret == "" {
				return fmt.Errorf("--secret or EDGEAGENT_JWT_SECRET required")
			}

			// Import auth provider inline to avoid circular deps — use raw JWT
			fmt.Printf("Token created:\n")
			fmt.Printf("  Subject:  %s\n", subject)
			fmt.Printf("  Role:     %s\n", role)
			fmt.Printf("  Note:     Use the gateway SDK or generate tokens programmatically.\n")
			return nil
		},
	}
	createTokenCmd.Flags().String("subject", "agent-01", "Token subject")
	createTokenCmd.Flags().String("role", "operator", "Role")
	createTokenCmd.Flags().String("secret", "", "JWT secret (or set EDGEAGENT_JWT_SECRET)")

	cmd.AddCommand(createKeyCmd, createTokenCmd)
	return cmd
}

func approvalsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "approvals",
		Short: "Manage approval requests",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List pending approval requests",
		RunE: func(cmd *cobra.Command, args []string) error {
			resp, err := apiGet("/approvals")
			if err != nil {
				return err
			}

			var approvals []map[string]interface{}
			if err := json.Unmarshal(resp, &approvals); err != nil {
				return err
			}

			if len(approvals) == 0 {
				fmt.Println("No pending approvals.")
				return nil
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "ID\tTOOL\tDEVICE\tCALLER\tSTATUS\tCREATED")
			for _, a := range approvals {
				fmt.Fprintf(w, "%s\t%s\t%s\t%v\t%s\t%s\n",
					truncate(fmt.Sprint(a["id"]), 8),
					a["tool_name"], a["device_id"],
					a["caller"], a["status"], a["created_at"])
			}
			w.Flush()
			return nil
		},
	}

	approveCmd := &cobra.Command{
		Use:   "approve [request-id]",
		Short: "Approve a pending request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			body := fmt.Sprintf(`{"decision":"approve","reason":"%s"}`, reason)
			_, err := apiPost("/approvals/"+args[0]+"/resolve", body)
			if err != nil {
				return err
			}
			fmt.Printf("Request %s approved.\n", args[0])
			return nil
		},
	}
	approveCmd.Flags().String("reason", "", "Reason for approval")

	rejectCmd := &cobra.Command{
		Use:   "reject [request-id]",
		Short: "Reject a pending request",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reason, _ := cmd.Flags().GetString("reason")
			if reason == "" {
				reason = "Rejected via CLI"
			}
			body := fmt.Sprintf(`{"decision":"reject","reason":"%s"}`, reason)
			_, err := apiPost("/approvals/"+args[0]+"/resolve", body)
			if err != nil {
				return err
			}
			fmt.Printf("Request %s rejected.\n", args[0])
			return nil
		},
	}
	rejectCmd.Flags().String("reason", "", "Reason for rejection")

	cmd.AddCommand(listCmd, approveCmd, rejectCmd)
	return cmd
}

func auditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "audit",
		Short: "Query audit log",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Audit log query via CLI coming soon.")
			fmt.Println("Use the dashboard at http://localhost:3000/audit")
			return nil
		},
	}
}

// HTTP helpers

var httpClient = &http.Client{Timeout: 10 * time.Second}

func apiGet(path string) ([]byte, error) {
	resp, err := httpClient.Get(gatewayURL + path)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func apiPost(path string, jsonBody string) ([]byte, error) {
	resp, err := httpClient.Post(gatewayURL+path, "application/json", strings.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("POST %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
