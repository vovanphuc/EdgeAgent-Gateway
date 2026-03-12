package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "0.1.0-alpha"

func main() {
	rootCmd := &cobra.Command{
		Use:   "edgeagent",
		Short: "EdgeAgent Gateway CLI",
		Long:  "Manage and interact with the EdgeAgent Gateway — Secure MCP Runtime for Physical Devices",
	}

	rootCmd.AddCommand(
		versionCmd(),
		statusCmd(),
		devicesCmd(),
		toolsCmd(),
		authCmd(),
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
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Checking gateway status...")
			// TODO: connect to gateway HTTP API and display status
			fmt.Println("Gateway: http://localhost:8080")
		},
	}
}

func devicesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "devices",
		Short: "Manage devices",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all devices",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: fetch from gateway API
			fmt.Println("Fetching devices...")
		},
	})

	return cmd
}

func toolsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tools",
		Short: "Manage MCP tools",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List available tools",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: fetch from gateway API
			fmt.Println("Fetching tools...")
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "call [tool-name]",
		Short: "Call an MCP tool",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: send tool call to gateway API
			fmt.Printf("Calling tool: %s\n", args[0])
		},
	})

	return cmd
}

func authCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "create-key",
		Short: "Create a new API key",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: generate API key
			fmt.Println("Creating API key...")
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "create-token",
		Short: "Create a new JWT token",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: generate JWT token
			fmt.Println("Creating JWT token...")
		},
	})

	return cmd
}
