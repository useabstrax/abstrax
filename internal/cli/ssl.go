package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"abstrax/internal/actions"
	"abstrax/internal/globals"
	"abstrax/internal/output"
	"abstrax/internal/services/ssl"
)

// NewSSLCmd returns the ssl command.
func NewSSLCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ssl",
		Short: "Manage SSL certificates (Certbot)",
	}

	cmd.AddCommand(newSSLInstallCmd())
	cmd.AddCommand(newSSLAddCmd())
	cmd.AddCommand(newSSLAdoptCmd())
	cmd.AddCommand(newSSLRemoveCmd())
	cmd.AddCommand(newSSLRenewCmd())
	cmd.AddCommand(newSSLStatusCmd())

	return cmd
}

func newSSLInstallCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Install Certbot and the nginx plugin",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireRootAndSupported(); err != nil {
				return err
			}

			svc := ssl.New(globals.Flags.DryRun, globals.Flags.Verbose)
			if err := svc.Install(cmd.Context(), ssl.InstallOptions{
				DryRun: globals.Flags.DryRun,
			}); err != nil {
				return err
			}

			return printSimpleResult(actions.SSLInstall,
				"Certbot and the nginx plugin installed.", nil)
		},
	}

	return cmd
}

func newSSLAddCmd() *cobra.Command {
	opts := ssl.AddOptions{RedirectHTTP: true}
	var domainsStr string

	cmd := &cobra.Command{
		Use:   "add <project>",
		Short: "Obtain an SSL certificate for a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.ProjectName = args[0]
			opts.DryRun = globals.Flags.DryRun

			if err := requireRootAndSupported(); err != nil {
				return err
			}

			if domainsStr != "" {
				opts.Domains = strings.Split(domainsStr, ",")
			}

			svc := ssl.New(opts.DryRun, globals.Flags.Verbose)
			if err := svc.Add(cmd.Context(), opts); err != nil {
				return err
			}

			return printSimpleResult(actions.SSLAdd,
				"SSL certificate obtained and installed.", nil)
		},
	}

	cmd.Flags().StringVar(&domainsStr, "domains", "", "Comma-separated domain names")
	cmd.Flags().StringVar(&opts.Email, "email", "", "Email for certificate registration")
	cmd.Flags().BoolVar(&opts.Staging, "staging", false, "Use Let's Encrypt staging server")
	cmd.Flags().BoolVar(&opts.RedirectHTTP, "redirect-http", true, "Redirect HTTP to HTTPS")

	return cmd
}

func newSSLAdoptCmd() *cobra.Command {
	opts := ssl.AdoptOptions{RedirectHTTP: true}
	var domainsStr string

	cmd := &cobra.Command{
		Use:   "adopt <project>",
		Short: "Give a project a certificate certbot already holds",
		Long: "Record an existing certbot certificate (a lineage under /etc/letsencrypt/live) on a project without\n" +
			"issuing a new one. A project with an nginx vhost has HTTPS written into it straight away; otherwise\n" +
			"HTTPS is written when the project's vhost is added. The certificate's renewal settings are not changed.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.ProjectName = args[0]
			opts.DryRun = globals.Flags.DryRun

			if err := requireRootAndSupported(); err != nil {
				return err
			}

			if domainsStr != "" {
				opts.Domains = strings.Split(domainsStr, ",")
			}

			svc := ssl.New(opts.DryRun, globals.Flags.Verbose)
			if err := svc.Adopt(cmd.Context(), opts); err != nil {
				return err
			}

			return printSimpleResult(actions.SSLAdopt,
				"Certificate "+opts.CertName+" adopted.", nil)
		},
	}

	cmd.Flags().StringVar(&opts.CertName, "cert-name", "", "Certbot certificate (lineage) name")
	cmd.Flags().StringVar(&domainsStr, "domains", "", "Comma-separated domain names (default: the names on the certificate)")
	cmd.Flags().BoolVar(&opts.RedirectHTTP, "redirect-http", true, "Redirect HTTP to HTTPS")
	_ = cmd.MarkFlagRequired("cert-name")

	return cmd
}

func newSSLRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <project>",
		Short: "Remove SSL certificate for a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireRootAndSupported(); err != nil {
				return err
			}

			svc := ssl.New(globals.Flags.DryRun, globals.Flags.Verbose)
			if err := svc.Remove(cmd.Context(), args[0]); err != nil {
				return err
			}

			return printSimpleResult(actions.SSLRemove,
				"SSL certificate removed.", nil)
		},
	}
}

func newSSLRenewCmd() *cobra.Command {
	opts := ssl.RenewOptions{}

	cmd := &cobra.Command{
		Use:   "renew",
		Short: "Renew SSL certificates",
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.DryRun = globals.Flags.DryRun
			if err := requireRootAndSupported(); err != nil {
				return err
			}

			svc := ssl.New(opts.DryRun, globals.Flags.Verbose)
			if err := svc.Renew(cmd.Context(), opts); err != nil {
				return err
			}

			return printSimpleResult(actions.SSLRenew, "Certificates renewed.", nil)
		},
	}

	cmd.Flags().StringVar(&opts.Project, "project", "", "Renew only this project's certificate")

	return cmd
}

func newSSLStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status [project]",
		Short: "Show SSL certificate status",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := ""
			if len(args) > 0 {
				projectName = args[0]
			}

			svc := ssl.New(false, globals.Flags.Verbose)
			statuses, err := svc.Status(cmd.Context(), projectName)
			if err != nil {
				return err
			}

			if machineOutput() {
				emitResult(output.Success(actions.SSLStatus, "", statuses))
				return nil
			}

			if len(statuses) == 0 {
				printer().Line("No SSL certificates found.")
				return nil
			}

			t := output.NewTable([]string{"PROJECT", "CERTIFICATE", "DOMAINS", "EXPIRY", "STATUS"})
			for _, s := range statuses {
				t.Append([]string{
					s.ProjectName,
					s.CertificateName,
					strings.Join(s.Domains, ", "),
					s.Expiry,
					s.Status,
				})
			}
			t.Render()
			return nil
		},
	}
}
