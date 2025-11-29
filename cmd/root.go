package cmd

import (
	"fmt"
	"os"

	blastoise "github.com/HalexV/pos-go-expert-desafio-stress-test/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "blastoise",
	Short: "A blastoise cli to flood the servers",
	Long: `A blastoise cli to flood the servers with a Hydro Pump attack.
	
	To flood a server, do:
	blastoise --url=http://someurl --requests=10 --concurrency=4
	
	--url: the server URL (required);
	--requests: total of requests to make (optional, default 1)
	--concurrency: total of parallel requests to make at time (optional, default 1)`,

	RunE: func(cmd *cobra.Command, args []string) error {
		url, _ := cmd.Flags().GetString("url")
		requests, _ := cmd.Flags().GetUint32("requests")
		concurrency, _ := cmd.Flags().GetUint32("concurrency")

		stats, err := blastoise.HydroPump(url, requests, concurrency)
		if err != nil {
			return err
		}

		fmt.Println(stats.Report())

		return nil
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {

	rootCmd.Flags().String("url", "", "Http URL address (required)")
	rootCmd.Flags().Uint32("requests", 1, "How many requests to make")
	rootCmd.Flags().Uint32("concurrency", 1, "How many parallel requests to make at time")

	rootCmd.MarkFlagRequired("url")
}
