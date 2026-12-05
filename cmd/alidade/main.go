package main

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/config"

	alidadev1alpha1 "github.com/blakeridgway/alidade/api/v1alpha1"
	"github.com/blakeridgway/alidade/internal/ttl"
)

var version = "dev"

func main() {
	root := &cobra.Command{
		Use:   "alidade",
		Short: "Take an accurate bearing on Kubernetes cost and capacity.",
	}

	root.AddCommand(
		&cobra.Command{
			Use:   "version",
			Short: "Print the version",
			Run:   func(cmd *cobra.Command, args []string) { fmt.Println(version) },
		},
		newReportCmd(),
		newTTLCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func newClient() (ctrlclient.Client, error) {
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(alidadev1alpha1.AddToScheme(scheme))
	return ctrlclient.New(config.GetConfigOrDie(), ctrlclient.Options{Scheme: scheme})
}

func newReportCmd() *cobra.Command {
	var namespace string

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Report rightsizing recommendations",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}

			var list alidadev1alpha1.RightsizingRecommendationList
			opts := []ctrlclient.ListOption{}
			if namespace != "" {
				opts = append(opts, ctrlclient.InNamespace(namespace))
			}
			if err := c.List(context.Background(), &list, opts...); err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAMESPACE\tWORKLOAD\tCURRENT CPU\tRECOMMENDED CPU\tSAVINGS")
			for _, rec := range list.Items {
				fmt.Fprintf(w, "%s\t%s\t%dm\t%dm\t%s\n",
					rec.Spec.Target.Namespace,
					rec.Spec.Target.Name,
					rec.Spec.Current.CPUMilli,
					rec.Spec.Recommended.CPUMilli,
					rec.Spec.EstimatedMonthlySavings,
				)
			}
			return w.Flush()
		},
	}

	cmd.Flags().StringVarP(&namespace, "namespace", "n", "", "namespace to report on")
	return cmd
}

func newTTLCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ttl",
		Short: "Inspect namespace TTLs",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List namespaces with an expiry",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := newClient()
			if err != nil {
				return err
			}

			var list corev1.NamespaceList
			if err := c.List(context.Background(), &list); err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAMESPACE\tEXPIRES-AT\tOWNER")
			for _, ns := range list.Items {
				expires := ns.Annotations[ttl.ExpiresAtAnnotation]
				if expires == "" {
					continue
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", ns.Name, expires, ns.Annotations[ttl.OwnerAnnotation])
			}
			return w.Flush()
		},
	})

	return cmd
}
