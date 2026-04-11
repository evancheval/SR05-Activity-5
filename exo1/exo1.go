package main

import (
	"flag"
	"fmt"
	"runtime"
)

// sommer calcule la somme d'un sous-tableau puis envoie le résultat sur le canal.
func sommer(tabint []int, res chan<- int) {
	somme := 0
	for _, valeur := range tabint {
		somme += valeur
	}
	res <- somme
}

func main() {

	// Lecture du paramètre -n : taille du tableau à construire.
	taille := flag.Int("n", 5, "taille")
	flag.Parse()

	if *taille <= 0 {
		fmt.Print("La taille doit être un entier strictement positif.\n")
		return
	}

	tabnum := make([]int, *taille)

	// Construction du tableau de nombres à sommer avec les n premiers entiers positifs ou nuls
	for i := 0; i < *taille; i++ {
		tabnum[i] = i
	}

	fmt.Print("tabnum = ", tabnum, "\n")

	// On utilise au plus n CPU pour éviter des tranches vides.
	var nbcpu = runtime.NumCPU()
	if nbcpu > *taille {
		nbcpu = *taille
	}
	fmt.Print("Nombre de CPU utilisés : ", nbcpu, "\n")

	var nbparcpu = *taille / (nbcpu)
	var reste = *taille % (nbcpu)
	fmt.Print("Nombre d'éléments par CPU : ", nbparcpu, "\n", "Reste : ", reste, "\n")

	resultat := make(chan int)

	// shift sert à répartir le reste (taille % nbcpu) sur les premières tranches.
	var shift = 0

	// Découpage du tableau en tranches et lancement d'une goroutine par tranche.
	for i := 0; i < nbcpu; i++ {
		var first_i = i*nbparcpu + shift
		if reste > shift {
			shift++
		}
		var last_i = (i+1)*nbparcpu + shift
		if last_i > *taille {
			last_i = *taille
		}
		fmt.Print("Addition de la range [", first_i, ":", last_i, "] ", tabnum[first_i:last_i], "\n")
		go sommer(tabnum[first_i:last_i], resultat)
	}

	// Agrégation des sommes partielles envoyées par chaque goroutine.
	total := 0
	for i := 0; i < nbcpu; i++ {
		total += <-resultat
	}

	fmt.Print("resultat = ", total, "\n")

	close(resultat)
}
