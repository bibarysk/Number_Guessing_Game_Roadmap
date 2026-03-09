package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	gameActive := true

	for gameActive {
		fmt.Println("Do you want to play? (yes/no)")

		scanner.Scan()
		answer := strings.TrimSpace(scanner.Text())
		var x, t int = rand.Intn(100) + 1, 0

		if answer == "yes" {

			for {
				fmt.Print("Enter your guess: ")
				scanner.Scan()
				input := strings.TrimSpace(scanner.Text())

				guess, err := strconv.Atoi(input)
				if err != nil {
					fmt.Println("Numbers only, please!")
					continue
				}

				t++

				if guess == x {
					fmt.Printf("Winner! It took %d tries.\n", t)
					break
				} else if guess < x {
					fmt.Println("Too low!")
				} else {
					fmt.Println("Too high!")
				}
			}
		} else {
			fmt.Println("Goodbye!")
			gameActive = false
		}
	}
}

/*

И так что я понял: у нас есть мукс (маршрутизатор), который обрабатывает запросы. Мы регистрируем функцию-обработчик для пути "/hello", которая отвечает "Hello world!" на каждый запрос. Затем мы запускаем сервер на порту 8080, и он будет слушать входящие HTTP-запросы. Когда кто-то обращается к http://localhost:8080/hello, сервер отвечает "Hello world!".
Так же мы можем передавать параметры в URL, например http://localhost:8080/hello?name=Ivan, и обрабатывать их внутри функции-обработчика. В этом случае мы можем извлечь параметр "name" и использовать его в ответе. Если параметр не передан, мы можем использовать значение по умолчанию, например "Аноним".
например вот такой код:
package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")

		if name == "" {
			name = "Аноним" // если параметр не передали
		}
		fmt.Fprintf(w, "Привет, %s! Ты вызвал функцию обработки имени.", name)
	})

	fmt.Println("Запущено на http://localhost:5000/hello?name=Ivan")
	http.ListenAndServe("localhost:5000", mux)
}


package main

import (
	"fmt"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")

		if name == "" {
			name = "Аноним" // если параметр не передали
		}
		fmt.Fprintf(w, "Привет, %s! Ты вызвал функцию обработки имени.", name)
	})

	fmt.Println("Запущено на http://localhost:5000/hello?name=Ivan")
	http.ListenAndServe("localhost:5000", mux)
package main

import "fmt"

func main() {
	pow := make([]int, 10)
	for i := range pow {
		pow[i] = 1 << uint(i) // == 2**i
	}
	for _, value := range pow {
		fmt.Printf("%d\n", value)
	}
}

func Pic(dx, dy int) [][]uint8 {
    pit := make([][]uint8, dy) 							// declare a [][] matrix

    for i := 0; i < dy; i++ {
        pit[i] = make([]uint8, dx)

        for j := 0; j < dx; j++ {
            pit[i][j] = uint8(i + j)
        }
    }
    return pit
}


package main

import "fmt"

type Vertex struct {
	Lat, Long float64
}

var m = map[string]Vertex{								// declare a map
	"Bell Labs": Vertex{
		40.68433, -74.39967,
	},
	"Google": Vertex{
		37.42202, -122.08408,
	},
}

func main() {
	fmt.Println(m)
	OR
	m := make(map[string]int)

	m["Answer"] = 42
	fmt.Println("The value:", m["Answer"])		// insert

	m["Answer"] = 48
	fmt.Println("The value:", m["Answer"])			//or update, same with insert

	delete(m, "Answer")
	fmt.Println("The value:", m["Answer"])			//delete

	v, ok := m["Answer"]
	fmt.Println("The value:", v, "Present?", ok) 	//
}

*/
