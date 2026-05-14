package repository

import "running-tracker/internal/model"

var runs []model.Run
var nextID = 1

func GetAll() []model.Run {
	return runs
}

func GetByID(id int) (*model.Run, bool) {
	for _, r := range runs {
		if r.ID == id {
			return &r, true
		}
	}
	return nil, false
}

func Create(run model.Run) model.Run {
	run.ID = nextID
	nextID++
	runs = append(runs, run)
	return run
}

func Update(id int, updated model.Run) (*model.Run, bool) {
	for i, r := range runs {
		if r.ID == id {
			updated.ID = id
			runs[i] = updated
			return &updated, true
		}
	}
	return nil, false
}

func Delete(id int) bool {
	for i, r := range runs {
		if r.ID == id {
			runs = append(runs[:i], runs[i+1:]...)
			return true
		}
	}
	return false
}
