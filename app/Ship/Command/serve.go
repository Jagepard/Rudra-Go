package Command

import (
	"fmt"
	"github.com/spf13/cobra"
)

func NewServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Запуск веб-сервера",
		Run: func(cmd *cobra.Command, args []string) {
			port, _ := cmd.Flags().GetInt("port")
			host, _ := cmd.Flags().GetString("host")
			fmt.Printf("Сервер запущен на %s:%d\n", host, port)
		},
	}

	cmd.Flags().Int("port", 8080, "порт сервера")
	cmd.Flags().String("host", "localhost", "хост сервера")

	return cmd
}
