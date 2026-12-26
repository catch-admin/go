package commands

import laravel "go.laravel.com"

func All() []laravel.Command {
	return []laravel.Command{&createAdminCommand{}, syncMenusCommand{}}
}
