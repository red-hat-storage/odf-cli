package get

import (
	"fmt"

	"github.com/red-hat-storage/odf-cli/cmd/odf/root"
	odfhealth "github.com/red-hat-storage/odf-cli/pkg/health"
	"github.com/rook/kubectl-rook-ceph/pkg/k8sutil"
	"github.com/rook/kubectl-rook-ceph/pkg/logging"
	"github.com/spf13/cobra"
)

var storageCapacityOutput string

var storageCapacity = &cobra.Command{
	Use:     "storage-capacity",
	Short:   "print storage capacity efficiency metrics",
	Long:    `Show how much storage is being saved through thin provisioning and compression. Reports provisioned vs actual usage, compression ratios, and a total efficiency number.`,
	Aliases: []string{"capacity"},
	Args:    cobra.NoArgs,
	Example: "odf get storage-capacity\nodf get storage-capacity -o json",
	PreRun: func(cmd *cobra.Command, args []string) {
		if _, err := k8sutil.WaitForPodToRun(cmd.Context(), root.ClientSets.Kube, rookOperatorNamespace(cmd), "app=rook-ceph-operator"); err != nil {
			logging.Fatal(err)
		}
	},
	Run: func(cmd *cobra.Command, _ []string) {
		operatorNS := rookOperatorNamespace(cmd)
		clusterNS := root.StorageClusterNamespace

		eff, err := odfhealth.GetStorageEfficiency(cmd.Context(), root.ClientSets, operatorNS, clusterNS)
		if err != nil {
			logging.Fatal(fmt.Errorf("failed to get storage efficiency: %w", err))
		}

		odfhealth.PrintStorageEfficiency(eff, storageCapacityOutput)
	},
}

func init() {
	storageCapacity.Flags().StringVarP(&storageCapacityOutput, "output", "o", "text", "output format: text, json")
}
