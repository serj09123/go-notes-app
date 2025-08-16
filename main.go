package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var notesFile = "notes.json"

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Использование: add/list/delete/search/edit/export")
		return
	}

	command := args[1]

	switch command {
	case "add":
		if len(args) < 3 {
			fmt.Println("Введите текст заметки")
			return
		}
		text := strings.Join(args[2:], " ")
		addNote(text)

	case "list":
		listNotes()

	case "delete":
		if len(args) < 3 {
			fmt.Println("Введите ID заметки для удаления")
			return
		}
		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("ID должен быть числом")
			return
		}
		deleteNote(id)

	case "search":
		if len(args) < 3 {
			fmt.Println("Введите слово для поиска")
			return
		}
		keyword := strings.ToLower(args[2])
		searchNotes(keyword)

	case "edit":
		if len(args) < 4 {
			fmt.Println("Использование: edit ID \"новый текст\"")
			return
		}
		id, err := strconv.Atoi(args[2])
		if err != nil {
			fmt.Println("ID должен быть числом")
			return
		}
		newText := strings.Join(args[3:], " ")
		editNote(id, newText)

	case "export":
		exportNotes()

	default:
		fmt.Println("Неизвестная команда")
	}
}

func loadNotes() []Note {
	file, err := os.ReadFile(notesFile)
	if err != nil {
		return []Note{}
	}
	var notes []Note
	json.Unmarshal(file, &notes)
	return notes
}

func saveNotes(notes []Note) {
	data, _ := json.MarshalIndent(notes, "", "  ")
	os.WriteFile(notesFile, data, 0644)
}

func addNote(text string) {
	notes := loadNotes()
	id := len(notes) + 1
	newNote := Note{ID: id, Text: text}
	notes = append(notes, newNote)
	saveNotes(notes)
	fmt.Println("Заметка добавлена!")
}

func listNotes() {
	notes := loadNotes()
	if len(notes) == 0 {
		fmt.Println("Нет заметок")
		return
	}
	for _, note := range notes {
		fmt.Printf("%d: %s\n", note.ID, note.Text)
	}
}

func deleteNote(id int) {
	notes := loadNotes()
	newNotes := []Note{}
	found := false

	for _, note := range notes {
		if note.ID != id {
			newNotes = append(newNotes, note)
		} else {
			found = true
		}
	}

	if !found {
		fmt.Printf("Заметка с ID %d не найдена\n", id)
		return
	}

	// Перенумерация ID
	for i := range newNotes {
		newNotes[i].ID = i + 1
	}

	saveNotes(newNotes)
	fmt.Println("Заметка удалена!")
}

func searchNotes(keyword string) {
	notes := loadNotes()
	found := false
	for _, note := range notes {
		if strings.Contains(strings.ToLower(note.Text), keyword) {
			fmt.Printf("%d: %s\n", note.ID, note.Text)
			found = true
		}
	}
	if !found {
		fmt.Println("Ничего не найдено")
	}
}

func editNote(id int, newText string) {
	notes := loadNotes()
	found := false
	for i := range notes {
		if notes[i].ID == id {
			notes[i].Text = newText
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("Заметка с ID %d не найдена\n", id)
		return
	}
	saveNotes(notes)
	fmt.Println("Заметка обновлена!")
}

func exportNotes() {
	notes := loadNotes()
	file, err := os.Create("notes.txt")
	if err != nil {
		fmt.Println("Ошибка при создании файла")
		return
	}
	defer file.Close()

	for _, note := range notes {
		file.WriteString(fmt.Sprintf("%d: %s\n", note.ID, note.Text))
	}
	fmt.Println("Заметки экспортированы в notes.txt")
}
