package main

import "fmt"

type Command struct{
	Name string
	Args []string
}

type Commands struct{
	Handlers map[string]func(*State, Command) error
}
func(c *Commands) Run(s *State, command Command) error {
	found, ok := c.Handlers[command.Name]
	if !ok {
		return fmt.Errorf("Unknown command: %s", command.Name)
	}

	return found(s, command)
}

func(c *Commands) Register(name string, handler func(*State, Command) error) {
	c.Handlers[name] = handler
}