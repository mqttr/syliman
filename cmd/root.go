/*
Copyright © 2026 NAME HERE git@mro.land

*/
package cmd

import (
	"os"
	"log"

	"github.com/spf13/cobra"

	"syliman/config"
	"syliman/linkman"
)



// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "syliman",
	Short: "A Symbolic Link Manager (inspired by GNU stow) using a configuration file",
	Long: `A symbolic link manager (inspired by GNU stow), but designed to use a configuration file.`,
	Run: func(cmd *cobra.Command, args []string) {
		configString, err := cmd.Flags().GetString("config")
		if err != nil {
			os.Exit(1)
		}
		conf, err := config.Load(configString)
		if err != nil {
			log.Fatalln(err)
		}

		dry, err := cmd.Flags().GetBool("dry")
		if err != nil {
			log.Fatalln(err)
		}
		if err = linkman.DoConfiguredLink(conf, dry); err != nil {
			log.Fatalln(err)
		}
	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringP("config", "c", "syliman.config.yaml", "Config file location")
	rootCmd.Flags().BoolP("dry", "d", false, "Run through symbolic link changes without without making any file system changes")
}

