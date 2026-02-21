package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/vibros68/dgraphcli/internal/dgraph"
)

type createTenant struct {
	cmd *cobra.Command
}

func newCreateTenant() *createTenant {
	ct := &createTenant{}
	ct.cmd = &cobra.Command{
		Use:   "create-tenant <user> <password>",
		Short: "Create a new namespace and a user belonging to it",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return ct.run(args)
		},
	}
	return ct
}

func (ct *createTenant) run(args []string) error {
	user := args[0]
	password := args[1]

	endpoint := viper.GetString("dgraph.alpha_endpoint")
	guardianUser := viper.GetString("dgraph.guardian_user")
	guardianPassword := viper.GetString("dgraph.guardian_password")
	outputCSV := viper.GetString("dgraph.output_csv")

	client := dgraph.NewClient(endpoint)

	fmt.Printf("Logging in as guardian user %q ...\n", guardianUser)
	accessJWT, err := client.Login(guardianUser, guardianPassword)
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	fmt.Println("Login successful.")

	fmt.Println("Creating namespace ...")
	namespaceID, err := client.CreateNamespace(accessJWT)
	if err != nil {
		return fmt.Errorf("create namespace: %w", err)
	}
	fmt.Printf("Namespace created with ID: %d\n", namespaceID)

	fmt.Printf("Logging into namespace %d as guardian ...\n", namespaceID)
	nsJWT, err := client.LoginToNamespace(guardianUser, guardianPassword, namespaceID)
	if err != nil {
		return fmt.Errorf("login to namespace %d: %w", namespaceID, err)
	}

	fmt.Printf("Creating user %q in namespace %d ...\n", user, namespaceID)
	if err := client.CreateUser(nsJWT, user, password); err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	fmt.Printf("User %q created successfully in namespace %d.\n", user, namespaceID)

	if err := ct.appendToCSV(outputCSV, namespaceID, user, password); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	fmt.Printf("Record appended to %s.\n", outputCSV)

	return nil
}

func (ct *createTenant) appendToCSV(path string, namespaceID int64, user, password string) error {
	needsHeader := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		needsHeader = true
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if needsHeader {
		if err := w.Write([]string{"namespace_id", "user", "password"}); err != nil {
			return err
		}
	}
	if err := w.Write([]string{strconv.FormatInt(namespaceID, 10), user, password}); err != nil {
		return err
	}
	w.Flush()
	return w.Error()
}
