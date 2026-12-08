package main

import (
	"errors"
	"fmt"
	"time"
)

type Todo struct {
	ID      int
	Title   string
	DueDate *time.Time
	Done    bool
}

type TodoStore struct {
	items  []Todo
	nextID int
}

// Create
func (s *TodoStore) CreateTodo(title string, dueDate time.Time) Todo {
	todo := Todo{
		ID:      s.nextID,
		Title:   title,
		DueDate: &dueDate,
		Done:    false,
	}
	s.nextID++
	s.items = append(s.items, todo)
	return todo
}

// Read(全件取得)
func (s *TodoStore) GetAllTodos() []Todo {
	return s.items
}

// Read(1件取得)
func (s *TodoStore) GetOneTodo(id int) (Todo, error) {
	for _, item := range s.items {
		if item.ID == id {
			return item, nil
		}
	}
	return Todo{}, errors.New("対象が見つかりません")
}

// Update
func (s *TodoStore) UpdateTodo(id int, title string, dueDate time.Time, done bool) (Todo, error) {
	for i, item := range s.items {
		if item.ID == id {
			s.items[i].Title = title
			s.items[i].DueDate = &dueDate
			s.items[i].Done = done
			return s.items[i], nil
		}
	}
	return Todo{}, errors.New("更新対象が見つかりません")
}

// Delete
func (s *TodoStore) DeleteTodo(id int) error {
	for i, item := range s.items {
		if item.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			return nil
		}
	}
	return errors.New("削除対象が見つかりません")
}

// メモリアドレスではなく年月日で表示するためのメソッド
func (t Todo) String() string {
	due := "なし"
	if t.DueDate != nil {
		due = t.DueDate.Format("2006-01-02")
	}
	return fmt.Sprintf("{ID:%d Title:%s DueDate:%s Done:%t}", t.ID, t.Title, due, t.Done)
}

func main() {
	// IDの初期値は1
	store := &TodoStore{nextID: 1}

	// "2006-01-02" は Go 独自のフォーマット指定（この数字の並びで年-月-日を表す）
	due1, err := time.Parse("2006-01-02", "2026-12-31")
	if err != nil {
		fmt.Println("日付の形式が不正です:", err)
		return
	}
	due2 := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.Local) // 直接指定

	// 作成
	task1 := store.CreateTodo("買い物", due1)
	task2 := store.CreateTodo("掃除", due2)

	// 全件取得
	fmt.Println("作成後", store.GetAllTodos())

	// 1件取得
	if found, err := store.GetOneTodo(task1.ID); err == nil {
		fmt.Println("ID-1:", found)
	}

	if found, err := store.GetOneTodo(task2.ID); err == nil {
		fmt.Println("ID-2:", found)
	}

	// 更新
	if _, err := store.UpdateTodo(task1.ID, "買い物", due1.AddDate(0, 0, 7), true); err == nil {
		fmt.Println("更新後", store.GetAllTodos())
	}

	// 削除
	if err := store.DeleteTodo(task2.ID); err == nil {
		fmt.Println("削除後", store.GetAllTodos())
	}

}
