package main

import (
	"flag"
	"fmt"
)

// filter implémente un étage du tamis :
// - publie le nombre premier courant,
// - filtre les multiples de ce premier,
// - crée récursivement l'étage suivant avec le prochain premier trouvé.
func filter(in <-chan int, res_channel chan<- int, prime int) {
	// Le premier courant est un nombre premier, on l'émet.
	res_channel <- prime

	// Canal de sortie de cet étage (nombres non divisibles par prime).
	new_primes_to_test := make(chan int)
	go func() {
		for n := range in {
			if n%prime != 0 {
				new_primes_to_test <- n
			}
		}
		close(new_primes_to_test)
	}()

	// Récupération du prochain nombre premier à partir du canal de sortie.
	next_prime, ok := <-new_primes_to_test

	// Veut dire qu'on a récolté tous les nombres premiers recherchés
	if !ok {
		// Plus de candidats : on ferme le canal résultat pour terminer le range du main.
		close(res_channel)
		return
	}

	// Chaînage récursif : un nouvel étage pour le prochain nombre premier.
	go filter(new_primes_to_test, res_channel, next_prime)
}

func main() {
	// Lecture du paramètre -n : borne supérieure de recherche des nombres premiers.
	n := flag.Int("n", 15, "max")
	flag.Parse()

	if *n <= 0 {
		fmt.Print("La borne supérieure doit être un entier strictement positif.\n")
		return
	}
	if *n < 2 {
		fmt.Print("Il n'y a pas de nombre premier inférieur ou égal à ", *n, ".\n")
		return
	}

	fmt.Print("Les nombres premiers jusqu'à ", *n, " sont :\n")

	// Génération des entiers candidats (de 3 à n) sur un canal.
	numbers := make(chan int)
	go func() {
		for i := 3; i <= *n; i++ {
			numbers <- i
		}
		close(numbers)
	}()

	// Lancement du tamis concurrent avec 2 comme premier nombre premier initial.
	primes := make(chan int)
	go filter(numbers, primes, 2)

	// Affichage des premiers au fur et à mesure jusqu'à fermeture du canal.
	for prime := range primes {
		fmt.Println(prime)
	}
}
