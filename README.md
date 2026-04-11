# SR05-Activity-5
## Contexte
Ce dépôt contient le travail réalisé dans le cadre du TD5 de l'Unité de Valeur SR05 (Algorithmes et Systèmes répartis) à l'Université de Technologie de Compiègne, au semestre de printemps 2026.

Le dossier `tuto` regroupe les fichiers utilisés pour découvrir progressivement le langage Go (syntaxe de base, fonctions, goroutines et canaux) avant la réalisation des deux exercices demandés.

## Exercice 1 : somme parallèle
### Architecture du programme
Le programme de l'exercice 1 est dans `exo1/exo1.go`.

Son architecture repose sur :
- une fonction `sommer(tabint []int, res chan<- int)` qui calcule la somme d'une tranche de tableau et envoie le résultat dans un canal ;
- une fonction principale qui :
	- lit l'argument `-n` (taille du tableau),
	- construit le tableau `[0, 1, ..., n-1]`,
	- détermine le nombre de CPU disponibles via `runtime.NumCPU()`,
	- découpe le tableau en sous-tableaux,
	- lance une goroutine par sous-tableau,
	- collecte les sommes partielles pour obtenir la somme totale.

### Utilisation
Exemple d'exécution :

```bash
go run exo1/exo1.go -n 20
```

Paramètre :
- `-n` : nombre d'éléments du tableau (valeur par défaut : 5).

### Fonctionnement
Le programme crée un tableau de `n` entiers puis répartit les éléments entre les CPUs disponibles. Si `n` n'est pas divisible par le nombre de CPU, les éléments restants sont distribués sur les premières tranches. Chaque goroutine additionne sa tranche et envoie la somme partielle sur un canal commun. Le programme principal attend toutes les sommes partielles puis les additionne.

### Parallélisme extrait
Le parallélisme vient de l'exécution concurrente des additions de sous-tableaux. La réduction finale (addition des sommes partielles) est séquentielle, mais la partie la plus coûteuse (la somme des éléments) est parallélisée. Le niveau de parallélisme effectif est borné par `min(n, nombre_de_CPU)`.

## Exercice 2 : crible concurrent
### Architecture du programme
Le programme de l'exercice 2 est dans `exo2/exo2.go`.

Son architecture suit un pipeline de filtres concurrent inspiré du crible d'Hoare :
- une fonction `filter(in <-chan int, res_channel chan<- int, prime int)` représente un étage du pipeline ;
- chaque étage :
	- publie son nombre premier,
	- élimine les multiples de ce premier,
	- transmet les autres nombres à un nouveau canal,
	- démarre récursivement un nouvel étage avec le prochain premier détecté ;
- la fonction principale génère les entiers candidats et lit les nombres premiers produits.

### Utilisation
Exemple d'exécution :

```bash
go run exo2/exo2.go -n 50
```

Paramètre :
- `-n` : borne supérieure de recherche des nombres premiers (valeur par défaut : 15).

### Fonctionnement
Le programme envoie d'abord les entiers de 3 à `n` dans un canal d'entrée. Le premier étage est initialisé avec `prime = 2`. Chaque étage filtre les multiples de son premier et passe les autres au suivant. Quand un étage ne reçoit plus de nouveau candidat, il ferme le canal de résultats, ce qui termine naturellement l'affichage dans `main`.

### Parallélisme extrait
Le parallélisme se rapproche d'un système distribué : plusieurs étages de filtrage peuvent fonctionner en même temps sur des valeurs différentes via différents canaux. De cette manière, chaque étage est indépendant mais coordonné par communication.

## Résumé
Les deux exercices montrent deux modèles de concurrence en Go :
- parallélisme de données pour la somme (découpage d'un même problème en sous-problèmes indépendants) ;
- parallélisme de tâches pour le crible (chaîne d'opérations indépendantes sur des flux de données via des canaux).