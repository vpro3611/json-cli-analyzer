package main

import (
	"fmt"
	"jsoncli/commands"
	"jsoncli/helpers"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No arguments provided")
		fmt.Println("Usage: go run { FileName } { command } {following data }")
		fmt.Println("Each action will be written to 'log.json', whic is created in the root of this program\nYou can view it right after your actions, typing 'log', however, it truncates after every single operation")
		return
	}
	currentCommand := os.Args[1]

	pathToLog, err := helpers.CreadeDirectoryAndFile()
	if err != nil {
		log.Fatalln(err)
	}

	switch currentCommand {
	case "filt":
		pathToFile := "."
		if len(os.Args) > 2 {
			pathToFile = os.Args[2]
			result, err := commands.ValidateJSON(pathToFile)
			if err != nil {
				log.Fatal(err)
			}
			if len(os.Args) > 4 {
				targetKey := os.Args[3]
				targetValString := os.Args[4]

				parsedTarget := helpers.ParseThis(targetValString)

				foundMatches, err := commands.FilterJson(result, targetKey, parsedTarget)
				if err != nil {
					log.Fatal(err)
				}

				if len(foundMatches) == 0 {
					fmt.Println("No matches found, it is empty!")
				}

				for i, item := range foundMatches {
					for key, value := range item {
						fmt.Printf("%d -> [%s] -> [%v]\n", i+1, key, value)
					}
				}
				err = helpers.EncodeToJSON(pathToLog, foundMatches)
				if err != nil {
					log.Fatalln(err)
				}
				if len(foundMatches) != 0 {
					fmt.Println("Result written to log.json")
				}
			} else {
				fmt.Println("No target key (criteria for find) inserted or no target value (criteria for value)")
				return
			}
		} else {
			fmt.Println("No path to JSON file inserted")
			return
		}
	case "log":
		if len(os.Args) > 2 {
			log.Fatalln("Too many arguments given\nUse only 'log'")
		}
		logDataAny, err := commands.ValidateJSON(pathToLog)
		if err != nil {
			log.Fatalln(err)
		}
		if logDataAny == nil {
			fmt.Println("Log is empty")
			return
		}
		err = commands.CheckLog(logDataAny)
		if err != nil {
			log.Fatalln(err)
		}

	case "findkey":
		pathToFile := "."
		var targetKey string
		if len(os.Args) > 3 {
			pathToFile = os.Args[2]
			targetKey = os.Args[3]
		} else {
			log.Fatalln("Not enouth args")
		}
		data, err := commands.ValidateJSON(pathToFile)
		if err != nil {
			log.Fatalln(err)
		}
		resultFoundByKey, err := commands.FindByInputKey(data, targetKey)
		if len(resultFoundByKey) == 0 {
			fmt.Println("No matches found, it is empty!")
			return
		}
		if err != nil {
			log.Fatalln(err)
		}
		for i, x := range resultFoundByKey {
			for k, v := range x {
				fmt.Printf("%d -> [%s] -> [%v]\n", i+1, k, v)
			}
		}
		err = helpers.EncodeToJSON(pathToLog, resultFoundByKey)
		if err != nil {
			log.Fatalln(err)
		}
		fmt.Println("Result written to log.json")
	case "pp":
		pathToFile := "."

		if len(os.Args) > 2 {
			pathToFile = os.Args[2]
		} else {
			fmt.Println("No path provided here")
		}
		data, err := commands.ValidateJSON(pathToFile)
		if err != nil {
			log.Fatalln(err)
		}
		err = commands.PrettyJsonOut(data)
		if err != nil {
			log.Fatalln(err)
		}
	}
}
