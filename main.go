package main

import (
	"fmt"
	"os"
	"strings"
)

const size = 20

type Grille struct {
	grille   [size][size]bool
	nbLine   int
	nbColumn int
}

func (g *Grille) Init() {
	g.nbLine = len(g.grille)
	g.nbColumn = len(g.grille[g.nbLine])
	g.grille = importPattern()
}

/*
	Les règles de Conway.

	Une cellule vivante avec 2 ou 3 voisins vivants → survit
	Une cellule morte avec exactement 3 voisins vivants → naît
	Sinon → meurt
*/

func importPattern() [size][size]bool {
	grilles := [size][size]bool{}
	text, err := os.ReadFile("pattern.txt")
	if err != nil {
		panic(err)
	}
	textStringify := string(text)
	lines := strings.Split(textStringify, "\r\n")
	for index, line := range lines {
		for indexLine, character := range line {
			if character == '1' {
				grilles[index][indexLine] = true
			} else {
				grilles[index][indexLine] = false
			}
		}
	}
	return grilles
}

func haveNeighbours(grille Grille, positionLine int, positionColumn int, deltaLine int, deltaColumn int) bool {
	return positionLine+deltaLine >= 0 && positionLine+deltaLine < len(grille.grille) && positionColumn+deltaColumn >= 0 && positionColumn+deltaColumn < len(grille.grille[positionLine]) && grille.grille[positionLine+deltaLine][positionColumn+deltaColumn] == true
}

func numbersOfNeighbours(grille Grille, positionLine int, positionColumn int) int {
	numberOfNeighbours := 0
	if haveNeighbours(grille, positionLine, positionColumn, 0, -1) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, 0, 1) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, -1, 0) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, 1, 0) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, -1, -1) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, -1, 1) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, 1, -1) {
		numberOfNeighbours++
	}
	if haveNeighbours(grille, positionLine, positionColumn, 1, 1) {
		numberOfNeighbours++
	}
	return numberOfNeighbours
}

func statusOfCells(grille Grille, positionLine int, positionColumn int) bool {
	isAlive := false
	numberOfNeighbours := numbersOfNeighbours(grille, positionLine, positionColumn)
	if grille.grille[positionLine][positionColumn] == true && numberOfNeighbours >= 2 && numberOfNeighbours < 4 {
		isAlive = true
	} else if grille.grille[positionLine][positionColumn] == false && numberOfNeighbours == 3 {
		isAlive = true
	}
	return isAlive
}

func makeCells(grille Grille) Grille {
	var newGrille = grille
	for i := 0; i < grille.nbLine; i++ {
		for j := 0; j < grille.nbColumn; j++ {
			newGrille.grille[i][j] = statusOfCells(grille, i, j)
		}
	}

	return newGrille
}

func afficheGrille(grille Grille) {
	for positionLine := 0; positionLine < grille.nbLine; positionLine++ {
		for positionColumn := 0; positionColumn < grille.nbColumn; positionColumn++ {
			if grille.grille[positionLine][positionColumn] == true {
				fmt.Print("*")
			} else {
				fmt.Print(".")
			}

			if positionColumn == grille.nbColumn-1 {
				fmt.Println("")
			}
		}
	}
}

func main() {

	var plateau Grille
	plateau.Init()

	afficheGrille(plateau)

	for i := 0; i < 60; i++ {
		plateau = makeCells(plateau)
		afficheGrille(plateau)
		fmt.Println("--------------------")
	}

}
