package process

import (
	"sort"
	"strings"
)

// Service ...
type Service struct {
	Name           string
	CurrentCommand int
}

// ServiceList ...
type ServiceList []Service

// Len is part of sort.Interface.
func (list ServiceList) Len() int {
	return len(list)
}

// Swap is part of sort.Interface.
func (list ServiceList) Swap(i, j int) {
	list[i], list[j] = list[j], list[i]
}

// Less is part of sort.Interface. It is implemented by calling the "by" closure in the sorter.
func (list ServiceList) Less(i, j int) bool {
	return strings.Compare(list[i].Name, list[j].Name) < 0
}

// List all services.
func (list ServiceList) List() []Service {
	sort.Sort(list)
	return list
}

// Add a service to the list.
func (list *ServiceList) Add(name string, currentCommand int) {
	*list = append(*list, Service{
		Name:           name,
		CurrentCommand: currentCommand,
	})
}
