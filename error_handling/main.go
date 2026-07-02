package main

import (
	"fmt"
	"log"
)


type Truck struct {
	id string
}

func (t *Truck) LoadCargo() error {
	return nil
}
func (t *Truck) UnLoadCargo() error {
	return nil
}

// ProcessTruck handles the loading and unloading of a truck
func processTruck(truck Truck) error {
	fmt.Printf("Processing Truck: %s\n", truck.id)
	if err := truck.LoadCargo(); err != nil {
		return fmt.Errorf("Error loading cargo: %w", err)
	}
	if err := truck.UnLoadCargo(); err != nil {
		return fmt.Errorf("Error unloading cargo: %w", err)
	}
	return nil
}

func main() {
	trucks := []Truck{
		{id: "Truck-1"},
		{id: "Truck-2"},
		{id: "Truck-3"},
	}

	for _, truck := range trucks {
		fmt.Printf("Truck %s arrived. \n", truck.id)

		if err := processTruck(truck); err != nil {
			log.Fatalf("Error Processing truck: %s", err)
		}



	}
}
