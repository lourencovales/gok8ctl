package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(newCompletionCmd())
}

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion <shell>",
		Short: "Generate shell completion script",
		Long: `Generate shell completion script for gok8ctl.

Supported shells: bash, zsh, fish

To enable completions:

Bash:
  $ source <(gok8ctl completion bash)
  # To load for every session:
  $ gok8ctl completion bash > /etc/bash_completion.d/gok8ctl

Zsh:
  $ source <(gok8ctl completion zsh)
  # To load for every session:
  $ gok8ctl completion zsh > "${fpath[1]}/_gok8ctl"

Fish:
  $ gok8ctl completion fish | source
  # To load for every session:
  $ gok8ctl completion fish > ~/.config/fish/completions/gok8ctl.fish`,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		DisableFlagsInUseLine: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return cmd.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return cmd.Root().GenFishCompletion(os.Stdout, true)
			}
			return nil
		},
	}
}
