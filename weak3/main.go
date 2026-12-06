package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Student struct {
	ID     int       `json:"id"`
	Name   string    `json:"name"`
	Grades []float64 `json:"grades"`
}

var students = make(map[int]Student)
var reader = bufio.NewReader(os.Stdin)

const fileName = "students.json"

func readInput(prompt string) string {
	fmt.Print(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

func readInt(prompt string) int {
	for {
		val, err := strconv.Atoi(readInput(prompt))
		if err == nil && val > 0 {
			return val
		}
		fmt.Println("Cilad: Fadlan geli tiro sax ah (ka weyn 0).")
	}
}

func readGrade(prompt string) float64 {
	for {
		val, err := strconv.ParseFloat(readInput(prompt), 64)
		if err == nil && val >= 0 && val <= 100 {
			return val
		}
		fmt.Println("Cilad: Dhibcuhu waa inay u dhexeeyaan 0 ilaa 100.")
	}
}

func saveData() {
	data, err := json.MarshalIndent(students, "", "  ")
	if err != nil {
		fmt.Println("Cilad kaydinta xogta:", err)
		return
	}
	os.WriteFile(fileName, data, 0644)
}

func loadData() {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return
	}
	json.Unmarshal(data, &students)
}

func addStudent(id int, name string, grades []float64) {
	if _, exists := students[id]; exists {
		fmt.Printf("Cilad: Arday leh ID %d horay ayuu u jiray!\n", id)
		return
	}
	students[id] = Student{ID: id, Name: name, Grades: grades}
	saveData()
	fmt.Printf("Ardayga '%s' si guul leh ayaa loogu daray!\n", name)
}

func calculateAverage(grades []float64) float64 {
	if len(grades) == 0 {
		return 0.0
	}
	var sum float64
	for _, grade := range grades {
		sum += grade
	}
	return sum / float64(len(grades))
}

func viewStudents() {
	if len(students) == 0 {
		fmt.Println("Ma jiraan wax arday ah oo diiwaangashan.")
		return
	}
	fmt.Println("\n--- LIISKA ARDAYDA ---")
	for _, s := range students {
		avg := calculateAverage(s.Grades)
		fmt.Printf("ID: %d | Magaca: %s | Dhibcaha: %v | Celceliska: %.2f\n", s.ID, s.Name, s.Grades, avg)
	}
	fmt.Println("---------------------")
}

func updateStudentGrades(id int, newGrades []float64) {
	student, exists := students[id]
	if !exists {
		fmt.Printf("Cilad: Lama helin arday leh ID %d.\n", id)
		return
	}
	student.Grades = newGrades
	students[id] = student
	saveData()
	fmt.Printf("Dhibcaha ardayga '%s' waa la cusboonaysiiyay!\n", student.Name)
}

func deleteStudent(id int) {
	if _, exists := students[id]; !exists {
		fmt.Printf("Cilad: Lama helin arday leh ID %d.\n", id)
		return
	}
	delete(students, id)
	saveData()
	fmt.Printf("Ardayga leh ID %d waa la tirtiray!\n", id)
}

func main() {
	loadData()

	for {
		fmt.Println("\n=== STUDENT GRADE MANAGEMENT SYSTEM ===")
		fmt.Println("1. Kudar Arday (Add Student)")
		fmt.Println("2. Arag Ardayda (View Students)")
		fmt.Println("3. Cusboonaysii Dhibcaha (Update Grades)")
		fmt.Println("4. Tirtir Arday (Delete Student)")
		fmt.Println("5. Ka bax (Exit)")

		choice := readInt("Dooro lambar (1-5): ")

		switch choice {
		case 1:
			id := readInt("Geli ID-ga ardayga: ")
			var name string
			for {
				name = readInput("Geli Magaca ardayga: ")
				if name != "" {
					break
				}
				fmt.Println("Cilad: Magacu ma bannaanaan karo.")
			}
			count := readInt("Immisa maaddo ayuu leeyahay? ")

			var grades []float64
			for i := 0; i < count; i++ {
				g := readGrade(fmt.Sprintf("Geli dhibcaha maaddada %d: ", i+1))
				grades = append(grades, g)
			}
			addStudent(id, name, grades)

		case 2:
			viewStudents()

		case 3:
			id := readInt("Geli ID-ga ardayga aad rabto inaad beddesho: ")
			if _, exists := students[id]; !exists {
				fmt.Printf("Cilad: Lama helin arday leh ID %d.\n", id)
				continue
			}
			count := readInt("Immisa maaddo oo cusub ayuu leeyahay? ")

			var newGrades []float64
			for i := 0; i < count; i++ {
				g := readGrade(fmt.Sprintf("Geli dhibcaha cusub ee maaddada %d: ", i+1))
				newGrades = append(newGrades, g)
			}
			updateStudentGrades(id, newGrades)

		case 4:
			id := readInt("Geli ID-ga ardayga aad tirtirayso: ")
			deleteStudent(id)

		case 5:
			fmt.Println("Mahadsanid! Nabad gelyo.")
			return

		default:
			fmt.Println("Fadlan dooro lambar sax ah (1 ilaa 5).")
		}
	}
}
