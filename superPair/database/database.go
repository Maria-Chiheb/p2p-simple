package database

import (
    "database/sql"
    "fmt"
    "log"
    "strings"
    _ "github.com/mattn/go-sqlite3"
)

// DB est la variable globale de connexion à la base de données
// toutes les fonctions de ce fichier l'utilisent
var DB *sql.DB

// InitDB initialise la base de données et crée la table si elle n'existe pas
func InitDB() {
    var err error

    // Ouvre (ou crée) le fichier index.db dans le dossier courant
    DB, err = sql.Open("sqlite3", "./index.db")
    if err != nil {
        log.Fatal("Erreur ouverture base de données:", err)
    }

    // Crée la table "pairs" si elle n'existe pas déjà
    _, err = DB.Exec(`
        CREATE TABLE IF NOT EXISTS pairs (
            id       INTEGER PRIMARY KEY AUTOINCREMENT,
            ip       TEXT NOT NULL,
            fichiers TEXT NOT NULL
        )
    `)
    if err != nil {
        log.Fatal("Erreur création table:", err)
    }

    fmt.Println("[DB] Base de données initialisée avec succès")
}

// RegisterPair enregistre un pair dans la base de données
// ip      : l'adresse IP du pair  ex: "192.168.1.5:9000"
// fichiers: les fichiers qu'il possède ex: "film.mp4,cours.pdf"
func RegisterPair(ip string, fichiers string) error {

    // On vérifie d'abord si ce pair existe déjà (même IP)
    var existingID int
    err := DB.QueryRow("SELECT id FROM pairs WHERE ip = ?", ip).Scan(&existingID)

    if err == sql.ErrNoRows {
        // Le pair n'existe pas encore → on l'insère
        _, err = DB.Exec(
            "INSERT INTO pairs (ip, fichiers) VALUES (?, ?)",
            ip, fichiers,
        )
        if err != nil {
            return fmt.Errorf("erreur insertion: %v", err)
        }
        fmt.Printf("[DB] Nouveau pair enregistré: %s avec fichiers: %s\n", ip, fichiers)

    } else {
        // Le pair existe déjà → on met à jour sa liste de fichiers
        _, err = DB.Exec(
            "UPDATE pairs SET fichiers = ? WHERE ip = ?",
            fichiers, ip,
        )
        if err != nil {
            return fmt.Errorf("erreur mise à jour: %v", err)
        }
        fmt.Printf("[DB] Pair mis à jour: %s avec fichiers: %s\n", ip, fichiers)
    }

    return nil
}

// SearchFile cherche quel pair possède le fichier demandé
// nomFichier : le fichier recherché ex: "film.mp4"
// retourne   : l'IP du pair qui le possède, ou "" si personne ne l'a
func SearchFile(nomFichier string) string {

    // On récupère tous les pairs de la base
    rows, err := DB.Query("SELECT ip, fichiers FROM pairs")
    if err != nil {
        log.Println("Erreur recherche:", err)
        return ""
    }
    defer rows.Close()

    // On parcourt chaque pair un par un
    for rows.Next() {
        var ip string
        var fichiers string

        rows.Scan(&ip, &fichiers)

        // On découpe la liste de fichiers par virgule
        // ex: "film.mp4,cours.pdf" → ["film.mp4", "cours.pdf"]
        listeFichiers := strings.Split(fichiers, ",")

        // On vérifie si le fichier cherché est dans cette liste
        for _, f := range listeFichiers {
            if strings.TrimSpace(f) == nomFichier {
                fmt.Printf("[DB] Fichier '%s' trouvé chez: %s\n", nomFichier, ip)
                return ip  // on retourne l'IP dès qu'on trouve
            }
        }
    }

    fmt.Printf("[DB] Fichier '%s' non trouvé\n", nomFichier)
    return ""  // personne ne possède ce fichier
}