package main

import (
    "fmt"
    "log"
    "net"
    "strings"
    "p2p-V2/superPair/database"
)

func main() {

    // Étape 1 : initialiser la base de données
    database.InitDB()

    // Étape 2 : démarrer le serveur TCP sur le port 9091
    listener, err := net.Listen("tcp", ":9091")
    if err != nil {
        log.Fatal("Erreur démarrage serveur:", err)
    }
    defer listener.Close()

    fmt.Println("=================================")
    fmt.Println("  SUPER-PAIR (INDEX) démarré    ")
    fmt.Println("  En écoute sur le port 9091    ")
    fmt.Println("=================================")

    // Étape 3 : boucle infinie — accepte les connexions
    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Println("Erreur acceptation connexion:", err)
            continue  // on ne plante pas, on continue à écouter
        }

        // Chaque connexion est gérée dans une goroutine séparée
        // comme ça plusieurs pairs peuvent se connecter en même temps
        go handleRequest(conn)
    }
}

// handleRequest gère une connexion entrante
// elle lit le message, identifie le type de demande
// et appelle la bonne fonction
func handleRequest(conn net.Conn) {
    defer conn.Close()

    // Lire le message envoyé par le pair
    buffer := make([]byte, 1024)
    n, err := conn.Read(buffer)
    if err != nil {
        log.Println("Erreur lecture message:", err)
        return
    }

    // Convertir les bytes en texte et nettoyer
    message := strings.TrimSpace(string(buffer[:n]))
    fmt.Println("\n[SERVEUR] Message reçu:", message)

    // Découper le message par "|"
    // ex: "REGISTER|192.168.1.5:9000|film.mp4,cours.pdf"
    // → ["REGISTER", "192.168.1.5:9000", "film.mp4,cours.pdf"]
    parts := strings.Split(message, "|")

    // Identifier le type de demande
    switch parts[0] {

    case "REGISTER":
        // Format attendu : REGISTER|ip|fichiers
        if len(parts) != 3 {
            conn.Write([]byte("ERREUR: format invalide\n"))
            return
        }
        ip := parts[1]
        fichiers := parts[2]

        err := database.RegisterPair(ip, fichiers)
        if err != nil {
            conn.Write([]byte("ERREUR: " + err.Error() + "\n"))
            return
        }

        conn.Write([]byte("OK: pair enregistré avec succès\n"))

    case "SEARCH":
        // Format attendu : SEARCH|nomFichier
        if len(parts) != 2 {
            conn.Write([]byte("ERREUR: format invalide\n"))
            return
        }
        nomFichier := parts[1]

        ipTrouvee := database.SearchFile(nomFichier)
        if ipTrouvee == "" {
            conn.Write([]byte("NOT_FOUND: personne ne possède ce fichier\n"))
        } else {
            conn.Write([]byte("FOUND|" + ipTrouvee + "\n"))
        }

    default:
        // Message inconnu
        conn.Write([]byte("ERREUR: commande inconnue\n"))
    }
}