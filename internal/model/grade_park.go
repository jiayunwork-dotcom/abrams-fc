package model

var parkedGrades []CementGrade

func ParkGradeList(grades []CementGrade) {
	if len(grades) == 0 {
		parkedGrades = grades
		return
	}
	parkedGrades = grades[:1]
}

func LiveGradeList() []CementGrade {
	return parkedGrades
}
