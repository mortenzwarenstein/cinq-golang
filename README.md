# CINQ workshop golang

## Requirements
- Clone deze repo 
- Installeer (golang)[https://go.dev/doc/install].
- Test of het werkt d.m.v. de volgende commando's
  - `go run cmd/example1/main.go`
  - De output met een werkende go-instantie moet zijn: 
    ```
      Hello, 21+21=42
      Hello, 10+32=42
      Hello, CINQ
      Hello from Internal
      Example
    ```
  - om het eindresultaat te runnen: `go run cmd/main.go`
## Opdrachten
### 0. Draai het project
Gebruik `go run cmd/main.go` en controleer of er twee regels gelogd worden:
```
  Brainstorm session started

  Brainstorm session complete
```

### 1. De thought instance
1. Een brainstorm sessie is niks zonder een ideeën en gedachten. In `internal/thought.go` ontbreekt echter elke vorm van denkwerk. Om dit te fixen
hebben we een `Thought` struct nodig (zie `cmd/example1/main.go` voor een voorbeeld).
2. Deze struct heeft in ieder geval de volgende velden nodig:
   - Een onderwerp (bv. `Subject`)
   - Een getal om de intensiteit van de gedachte aan te geven (bv. `Intensity`)
   - Blijft de gedachte hangen? (bv. `Forgettable`)
   - Hoe lang blijft de gedachte hangen? (bv. `Lifespan`)

    Heb je zelf nog ideeën? Schroom niet om ze te implementeren!
3. De `Thought` heeft een constructor nodig. Implementeer een `NewThought()` in `internal/thought.go` en zorg ervoor dat
deze een `Thought` struct teruggeeft. `NewThought()` accepteert een `string` voor het onderwerp. Randomize de intensiteit, of het blijft hangen en hoe lang.
   (Gebruik hiervoor `math/rand`)
    - Tip: gebruik `rand.Intn(x)` om een random getal tussen 0 en x te genereren. Voor tijd (`Lifespan`) kun je een combinatie van `time.Duration`, `rand.Intn` en `time.Second` gebruiken.
4. Laten we de gedachte aanmaken in `cmd/main.go`: definieer een `thought` variable en initialiseer een `Thought`.
5. Een gedachte heeft een onderwerp nodig. Roep uit `internal/inspiration.go` de functie `GetThoughtFromInspiration` om die op te halen.
6. Tijd om de gedachte tot leven te brengen: Implementeer `Spark()` in `internal/thought.go`. Check of een gedachte niet vervliegt en print dit (bijv. sparked/faded) en het onderwerp.
   Gebruik hiervoor bijv. `fmt.Printf()` (of een van de andere print functies in `fmt`)
7. Roep `Spark()` uit `cmd/main.go` aan en watch the magic happen door de applicatie te draaien (`go run cmd/main.go`).

### 2. A train of thoughts
1. Allemaal leuk en aardig die gedachten, maar het is er nu maar één. Vervang de `thought` variable in `cmd/main.go` met een `slice` van `Thought`-structs (gebruik `make`).
2. Zorg dat elke entry van de `slice` gevuld is met een `Thought` (let op, `make` initialiseert een `slice` met een zero-value: `nil` voor structs).
3. Een gedachte popt natuurlijk niet altijd zomaar gelijk op. Introduceer een kleine bedenktijd in `Spark()` (gebruik hier bijvoorbeeld `Lifespan` uit de `Thought` struct)
    - Tip: `cmd/example2/main.go`
4. Loop over de gedachten en breng ze weer tot leven met `Spark()`
5. Zie wat er gebeurt als je het draait! (`go run cmd/main.go`) - Als het goed is zouden er een paar gedachten voorbij moeten komen.
    - Optioneel: log de executietijd van je applicatie en schrijf 'm ergens op.
6. De gedachten zijn alleen allemaal netjes op volgorde en nemen rustig de tijd voordat de volgende gedachten oppopt. In mijn hoofd gaat dat echter vaak nét even wat anders.
Eigenlijk werken ze een beetje zoals go-routines, dus laten we dat gaan implementeren. Simpeler kan eigenlijk niet, zet de `go` keyword voor de `Spark()` functie.
7. Run het programma opnieuw en zie wat er gebeurt. 
   - Alle output lijkt nu helemaal te ontbreken! Dat komt omdat de main-functie klaar is voordat de goroutines iets kunnen doen. De main functie wacht (nog) niet.
8. Om dit te implementeren hebben we een `WaitGroup` nodig. Een WaitGroup houdt simpelweg een telling bij van `goroutines` en bestaat uit 3 delen:
    - Het toevoegen van een taak binnen de `WaitGroup` dmv `Add()`: Dit doe je in principe voordat je de taak gaat uitvoeren
    - Het wachten tot alle taken van de `WaitGroup` zijn voltooid dmv `Wait()`: Dit doe je op het moment dat je wilt dat alle acties zijn voltooid
    - Het aftikken van een taak doe je dmv `WaitGroup.Done()` en trap je af als de functie die je in een `goroutine` stopt klaar is, bijvoorbeeld in `Thought.Spark()` (`cmd/example2/main.go` bevat een voorbeeld hoe je `defer` hiervoor kan gebruiken)
9. Run het programma nogmaals en zie je gedachten weer verschijnen, dit keer wat meer door elkaar en tegelijk.
    - Optioneel 1: log de executietijd nogmaals en vergelijk met stap 5