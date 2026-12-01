package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	var input []int

	// open file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	// close file at the end of reding it
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.Fields(scanner.Text())

		num, _ := strconv.Atoi(line[0])

		input = append(input, num)
	}

	if scanner.Err() != nil {
		log.Fatal(scanner.Err().Error())
	}

	answer1 := part1(input)
	answer2 := part2(input)

	fmt.Println("------- Answer 1 --------")
	fmt.Println(answer1)
	fmt.Println("------- Answer 2 --------")
	fmt.Println(answer2)

}

// Part 1

func part1(input []int) any {
	idCount := getCounts(input)

	maxId := max(idCount)
	delete(idCount, maxId)
	maxId2 := max(idCount)
	delete(idCount, maxId2)
	maxId3 := max(idCount)
	delete(idCount, maxId3)

	answer := maxId*maxId2*maxId3

	return answer
}

// Part 2
func part2(input []int) any {
	idCount := getCounts(input)

	minId := min(idCount)
	delete(idCount, minId)
	minId2 := min(idCount)
	delete(idCount, minId2)
	minId3 := min(idCount)
	delete(idCount, minId3)

	answer := minId*minId2*minId3

	return answer
}


// Helper functions

func getCounts(ids []int) map[int]int {

	var idCount = make(map[int]int)

	for i := range ids {
		id := ids[i]

		if idCount[id] == 0 {
			idCount[id] = 1
		} else {
			idCount[id] = idCount[id] + 1
		}
	}

	return idCount
}

func max(ids map[int]int) int {
	maxId := 0
	maxCount := 0

	for key, value := range ids {
		if maxCount < value {
			maxId = key
			maxCount = value
		}
	}

	return maxId
}


func min(ids map[int]int) int {
	var minId int
	var minCount int

	for key, value := range ids {
		if minCount == 0 {
			minCount = value
		}

		if minCount > value {
			minId = key
			minCount = value
		}
	}

	return minId
}

