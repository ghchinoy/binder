package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ghchinoy/binder/pkg/binder"
	"github.com/ghchinoy/binder/pkg/binder/render"
	"github.com/ghchinoy/binder/pkg/clijson"
	"github.com/ghchinoy/binder/pkg/okf"
)

func newValidateCmd(codec okf.Codec) *cobra.Command {
	var (
		jsonOut bool
		strict  bool
		specVer string
	)
	// Construct the shared service ONCE with the composition root's codec (it is
	// stateless and safe for concurrent use); the RunE closure reuses it.
	svc := binder.New(codec)
	cmd := &cobra.Command{
		Use:   "validate <bundle>",
		Short: "Check a bundle for OKF v0.3 / v0.2 conformance (spec §11)",
		Long: "Validate checks the hard conformance rules: every concept frontmatter block\n" +
			"parses as a YAML mapping, and reserved files (index.md, log.md) follow §8/§9.\n" +
			"In OKF v0.3 bundles, non-reserved .md files without frontmatter or type\n" +
			"(such as README.md) are skipped with an advisory warning; in v0.2 bundles,\n" +
			"missing frontmatter or type is a hard error. Trust well-formedness is\n" +
			"reported as advisories; validate NEVER rejects a bundle for missing optional\n" +
			"fields, unknown keys, unknown type values, broken links, or absent trust\n" +
			"families.",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// One code path: the service owns validate.Bundle and auto-detects spec
			// from root index.md when --spec is omitted.
			res, err := svc.Validate(cmd.Context(), binder.ValidateRequest{
				Bundle:  args[0],
				Spec:    okf.SpecVersion(specVer),
				Version: binder.Version,
			})
			if err != nil {
				return err
			}

			// Report is ALWAYS emitted before the gate signals, so the gate never
			// suppresses output. The gate decision (hard §11 non-conformance always
			// gates; trust advisories gate only under --strict) is the Result's,
			// defined once in the service.
			out := cmd.OutOrStdout()
			if jsonOut {
				if encErr := res.EncodeJSON(out); encErr != nil {
					return fmt.Errorf("encoding json report: %w", encErr)
				}
				return res.Gate(strict)
			}
			fmt.Fprint(out, render.Validate(res))
			return res.Gate(strict)
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, "emit the validation result as deterministic JSON (schema "+clijson.SchemaVersion+") instead of prose")
	cmd.Flags().BoolVar(&strict, "strict", false, "gate (exit 1) on trust well-formedness advisories, not just hard non-conformance")
	cmd.Flags().StringVar(&specVer, "spec", "", "override OKF spec version (0.3 or 0.2; default auto-detects from root index.md)")
	return cmd
}
