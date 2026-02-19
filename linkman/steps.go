package linkman

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
)

type steps struct {
	UndoStack *stack[func() error]
}

func Steps() *steps {
	return &steps{
		UndoStack: Stack[func() error](),
	}
}

func (s *steps) UndoAll() []error {
	undoErrors := make([]error, 0)
	for s.UndoStack.Length() != 0 {
		if err := s.Undo(); err != nil {
			undoErrors = append(undoErrors, err)
		}
	}
	return undoErrors
}

func (s *steps) Undo() error {
	undoFunc, err := s.UndoStack.Pop()
	if err != nil {
		return err
	}
	return undoFunc()
}

func (s *steps) UndoCount(i int) []error {
	undoErrors := make([]error, 0)
	for i > 0 && s.UndoStack.Length() > 0 {
		if err := s.Undo(); err != nil {
			undoErrors = append(undoErrors, err)
		}
		i-=1
	}
	return undoErrors
}

func (s *steps) Move(from string, to string) error {
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf("Cannot move %s to %s as there is already a file there", from, to)
	}
	if err := os.MkdirAll(path.Dir(to), 0755); err != nil {
		return err
	}
	if err := os.Rename(from, to); err != nil {
		return err
	}

	s.UndoStack.Push(func() error {
		return os.Rename(from, to)
	})
	return nil
}

func (s *steps) Link(link string, file string) error {
	if err := os.Symlink(file, link); err != nil {
		return err
	}
	s.UndoStack.Push(func() error {
		filePath, err := filepath.EvalSymlinks(link)
		if err != nil {
			return nil // Link is no longer there
		}
		if filePath != file {
			return fmt.Errorf(
				"%s is pointing to the wrong file %s instead of %s",
				link,
				filePath,
				file,
			)
		}
		return nil
	})
	return nil
}

