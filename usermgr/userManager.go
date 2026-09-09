package usermgr

import (
	"database/sql"
	"log"
	"sync"

	_ "modernc.org/sqlite"
)

type UserManager struct {
	mu sync.Mutex
	db *sql.DB
}

func NewUserManager(dbPath string) *UserManager {
	db, err := sql.Open("sqlite", dbPath)

	if err != nil {
		log.Fatal("Failed to open SQLite:", err)
	}

	createTableString := `CREATE TABLE IF NOT EXISTS subscribers (chat_id INTEGER PRIMARY KEY);`

	if _, err := db.Exec(createTableString); err != nil {
		log.Fatal("Failed to open or create DB:", err)
	}

	return &UserManager{
		db: db,
	}
}

func (um *UserManager) Add(chatID int64) error {
	um.mu.Lock()
	defer um.mu.Unlock()

	_, err := um.db.Exec("INSERT OR IGNORE INTO subscribers (chat_id) VALUES (?)", chatID)

	return err
}

func (um *UserManager) Check(chatID int64) (bool, error) {
	um.mu.Lock()
	defer um.mu.Unlock()

	var exists bool

	err := um.db.QueryRow("SELECT EXISTS (SELECT 1 FROM subscribers WHERE chat_id = ?)", chatID).Scan(&exists)
	if err != nil {
		log.Fatal("Failed to check:", err)
	}

	return exists, err
}

func (um *UserManager) Remove(chatID int64) error {
	um.mu.Lock()
	defer um.mu.Unlock()

	_, err := um.db.Exec("DELETE FROM subscribers WHERE chat_id = ?", chatID)

	return err
}

func (um *UserManager) GetAll() ([]int64, error) {
	um.mu.Lock()
	defer um.mu.Unlock()

	rows, err := um.db.Query("SELECT chat_id FROM subscribers")

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIds []int64

	if rows.Err() == nil {
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				continue
			}

			userIds = append(userIds, id)
		}
	}

	return userIds, nil
}
