package main

import (
    "bufio"
    "fmt"
    "io"
    "log"
    "net"
    "os"
    "path/filepath"
    "strings"
)

const INDEX_ADDR = "localhost:9091"

func main() {
    // Vérifier qu'on a bien 2 arguments : port et dossier
    if len(os.Args) < 3 {
        fmt.Println("Usage: go run main.go <port> <dossier_fichiers>")
        fmt.Println("Exemple: go run main.go 9000 ../filesA")
        os.Exit(1)
    }

    pairPort := ":" + os.Args[1]   // "9000" → ":9000"
    filesDir := os.Args[2]         // "../filesA"

    fmt.Println("=================================")
    fmt.Println("  PAIR démarré sur port", pairPort)
    fmt.Println("  Dossier fichiers:", filesDir)
    fmt.Println("=================================")

    // Étape 1 : récupérer la liste des fichiers locaux
    mesFichiers := getLocalFiles(filesDir)
    if mesFichiers == "" {
        fmt.Println("[ATTENTION] Aucun fichier trouvé dans", filesDir)
    }

    // Étape 2 : s'enregistrer auprès du Super-Pair
    monIP := "localhost" + pairPort
    registerToIndex(monIP, mesFichiers)

    // Étape 3 : lancer le listener en arrière-plan
    go startListener(pairPort, filesDir)

    // Étape 4 : menu interactif
    startMenu(filesDir)
}

// ─────────────────────────────────────────────
//  FONCTION 1 : récupérer les fichiers locaux
// ─────────────────────────────────────────────

func getLocalFiles(filesDir string) string {
    var fichiers []string

    entries, err := os.ReadDir(filesDir)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de lire le dossier:", err)
        return ""
    }

    for _, entry := range entries {
        if !entry.IsDir() {
            fichiers = append(fichiers, entry.Name())
        }
    }

    return strings.Join(fichiers, ",")
}

// ─────────────────────────────────────────────
//  FONCTION 2 : s'enregistrer auprès de l'index
// ─────────────────────────────────────────────

func registerToIndex(monIP string, mesFichiers string) {
    conn, err := net.Dial("tcp", INDEX_ADDR)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de contacter le Super-Pair:", err)
        return
    }
    defer conn.Close()

    message := "REGISTER|" + monIP + "|" + mesFichiers
    conn.Write([]byte(message))

    buffer := make([]byte, 1024)
    n, _ := conn.Read(buffer)
    fmt.Println("[INDEX] Réponse:", strings.TrimSpace(string(buffer[:n])))
}

// ─────────────────────────────────────────────
//  FONCTION 3 : listener permanent (mode serveur)
// ─────────────────────────────────────────────

func startListener(port string, filesDir string) {
    listener, err := net.Listen("tcp", port)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de démarrer le listener:", err)
        return
    }
    defer listener.Close()

    fmt.Println("[LISTENER] En écoute sur", port)

    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Println("[LISTENER] Erreur acceptation:", err)
            continue
        }
        go handleFileRequest(conn, filesDir)
    }
}

// handleFileRequest gère la demande d'un pair qui veut un fichier
func handleFileRequest(conn net.Conn, filesDir string) {
    defer conn.Close()

    buffer := make([]byte, 1024)
    n, err := conn.Read(buffer)
    if err != nil {
        log.Println("[LISTENER] Erreur lecture:", err)
        return
    }

    nomFichier := strings.TrimSpace(string(buffer[:n]))
    fmt.Println("\n[LISTENER] Demande reçue pour:", nomFichier)

    cheminFichier := filepath.Join(filesDir, nomFichier)

    file, err := os.Open(cheminFichier)
    if err != nil {
        conn.Write([]byte("ERREUR: fichier non trouvé\n"))
        fmt.Println("[LISTENER] Fichier non trouvé:", nomFichier)
        return
    }
    defer file.Close()

    bytesCopies, err := io.Copy(conn, file)
    if err != nil {
        log.Println("[LISTENER] Erreur envoi fichier:", err)
        return
    }

    fmt.Printf("[LISTENER] Fichier '%s' envoyé (%d bytes)\n", nomFichier, bytesCopies)
}

// ─────────────────────────────────────────────
//  FONCTION 4 : menu interactif
// ─────────────────────────────────────────────

func startMenu(filesDir string) {
    scanner := bufio.NewScanner(os.Stdin)

    for {
        fmt.Println("\n╔══════════════════════════════╗")
        fmt.Println("║        MENU DU PAIR          ║")
        fmt.Println("╠══════════════════════════════╣")
        fmt.Println("║  1. Chercher un fichier      ║")
        fmt.Println("║  2. Voir mes fichiers locaux ║")
        fmt.Println("║  3. Quitter                  ║")
        fmt.Println("╚══════════════════════════════╝")
        fmt.Print("Votre choix: ")

        scanner.Scan()
        choix := strings.TrimSpace(scanner.Text())

        switch choix {
        case "1":
            fmt.Print("Nom du fichier recherché: ")
            scanner.Scan()
            nomFichier := strings.TrimSpace(scanner.Text())
            searchAndDownload(nomFichier, filesDir)

        case "2":
            fmt.Println("\nMes fichiers locaux:")
            mesFichiers := getLocalFiles(filesDir)
            for _, f := range strings.Split(mesFichiers, ",") {
                fmt.Println("  →", f)
            }

        case "3":
            fmt.Println("Au revoir !")
            os.Exit(0)

        default:
            fmt.Println("[ERREUR] Choix invalide")
        }
    }
}

// ─────────────────────────────────────────────
//  FONCTION 5 : chercher et télécharger
// ─────────────────────────────────────────────

func searchAndDownload(nomFichier string, filesDir string) {
    fmt.Println("\n[CLIENT] Recherche de", nomFichier, "auprès de l'index...")

    conn, err := net.Dial("tcp", INDEX_ADDR)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de contacter le Super-Pair:", err)
        return
    }

    conn.Write([]byte("SEARCH|" + nomFichier))

    buffer := make([]byte, 1024)
    n, _ := conn.Read(buffer)
    reponse := strings.TrimSpace(string(buffer[:n]))
    conn.Close()

    fmt.Println("[CLIENT] Réponse de l'index:", reponse)

    if strings.HasPrefix(reponse, "NOT_FOUND") {
        fmt.Println("[CLIENT] Fichier introuvable sur le réseau.")
        return
    }

    if !strings.HasPrefix(reponse, "FOUND|") {
        fmt.Println("[CLIENT] Réponse inattendue:", reponse)
        return
    }

    ipPair := strings.Split(reponse, "|")[1]
    fmt.Println("[CLIENT] Fichier trouvé chez:", ipPair)

    downloadFromPair(ipPair, nomFichier, filesDir)
}

func downloadFromPair(ipPair string, nomFichier string, filesDir string) {
    fmt.Println("[CLIENT] Connexion à", ipPair, "pour télécharger", nomFichier)

    conn, err := net.Dial("tcp", ipPair)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de contacter le pair:", err)
        return
    }
    defer conn.Close()

    conn.Write([]byte(nomFichier))

    cheminSauvegarde := filepath.Join(filesDir, "recu_"+nomFichier)
    fichierLocal, err := os.Create(cheminSauvegarde)
    if err != nil {
        fmt.Println("[ERREUR] Impossible de créer le fichier local:", err)
        return
    }
    defer fichierLocal.Close()

    bytesRecus, err := io.Copy(fichierLocal, conn)
    if err != nil {
        fmt.Println("[ERREUR] Erreur réception fichier:", err)
        return
    }

    fmt.Printf("[CLIENT] ✅ Fichier '%s' téléchargé avec succès (%d bytes)\n",
        nomFichier, bytesRecus)
    fmt.Println("[CLIENT] Sauvegardé sous:", cheminSauvegarde)
}