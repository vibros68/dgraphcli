package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "dgraphcli",
	Short: "CLI tool for managing Dgraph namespaces and users",
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "path to config file (default: ./config.yaml)")

	rootCmd.AddCommand(newCreateTenant().cmd)
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
	}

	viper.SetDefault("dgraph.alpha_endpoint", "http://localhost:8080/admin")
	viper.SetDefault("dgraph.guardian_user", "groot")
	viper.SetDefault("dgraph.guardian_password", "password")
	viper.SetDefault("dgraph.output_csv", "tenants.csv")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintln(os.Stderr, "error reading config:", err)
			os.Exit(1)
		}
	}
}
