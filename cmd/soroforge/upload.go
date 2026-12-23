package main

import (
	"os"

	"github.com/soroworks/soroforge/internal/deploy"
	"github.com/spf13/cobra"
)

func newUploadCmd() *cobra.Command {
	var (
		dryRun bool
		yes    bool
		notes  string
	)

	cmd := &cobra.Command{
		Use:   "upload <alias>",
		Short: "Install a contract's WASM on-chain without deploying or upgrading",
		Long: `Upload a contract's bytecode so it is addressable by its hash.

Nothing is deployed or upgraded: no contract instance is created and no
existing contract changes. This is the first half of a governance-driven
upgrade — upload the new bytecode, put its hash in a proposal, and let a
separate party call the contract's upgrade function later. The hash is printed
so it can go straight into that proposal.

If the exact bytecode is already on-chain the upload is skipped, because
uploading is content-addressed and a second copy would be a no-op that still
costs a transaction.

Use --dry-run to assemble and simulate without submitting or recording
anything.

On a network marked protected: true in soroforge.yaml, a real upload prints
what will happen and requires you to type the network name. --yes skips the
prompt for CI; without a terminal on stdin and without --yes the command
refuses rather than hanging. --dry-run never prompts.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// A dry run writes nothing, so it does not need a database.
			a, err := newApp(cmd.Context(), appOptions{
				requireSigner: true,
				storeOptional: dryRun,
			})
			if err != nil {
				return err
			}
			defer a.Close()

			networkName, network, err := a.cfg.Network(flags.network)
			if err != nil {
				return err
			}
			if err := confirmProtected(cmd.ErrOrStderr(), os.Stdin, stdinIsTerminal(),
				networkName, network, "upload", args[0], yes, dryRun); err != nil {
				return err
			}

			result, err := a.service.Upload(cmd.Context(), deploy.UploadRequest{
				Alias:   args[0],
				Network: flags.network,
				Notes:   notes,
				DryRun:  dryRun,
				Actor:   "cli",
			})
			if err != nil {
				return err
			}
			return printUploadResult(cmd.OutOrStdout(), result)
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false,
		"assemble and simulate without submitting or recording anything")
	cmd.Flags().BoolVar(&yes, "yes", false,
		"skip the typed confirmation on protected networks (for CI)")
	cmd.Flags().StringVar(&notes, "notes", "",
		"free-form note recorded with this upload (e.g. a ticket or release tag)")
	attachAliasCompletion(cmd)

	return cmd
}
