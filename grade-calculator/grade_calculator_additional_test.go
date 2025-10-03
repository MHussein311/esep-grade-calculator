package esepunittests

import "testing"

func TestComputeAverageEmpty(t *testing.T) {
	avg := computeAverage([]Grade{})
	if avg != 0 {
		t.Errorf("expected average 0 for empty slice; got %d", avg)
	}
}

func TestComputeAverageMultiple(t *testing.T) {
	grades := []Grade{
		{Name: "a1", Grade: 80, Type: Assignment},
		{Name: "a2", Grade: 100, Type: Assignment},
	}
	avg := computeAverage(grades)
	if avg != 90 {
		t.Errorf("expected 90; got %d", avg)
	}
}

func TestBoundaryGrades(t *testing.T) {
	cases := []struct {
		a, e, es int
		want     string
	}{
		{90, 90, 90, "A"},
		{89, 89, 89, "B"},
		{80, 80, 80, "B"},
		{79, 79, 79, "C"},
		{70, 70, 70, "C"},
		{69, 69, 69, "D"},
		{60, 60, 60, "D"},
		{59, 59, 59, "F"},
	}

	for _, c := range cases {
		gc := NewGradeCalculator()
		gc.AddGrade("asg", c.a, Assignment)
		gc.AddGrade("ex", c.e, Exam)
		gc.AddGrade("es", c.es, Essay)
		got := gc.GetFinalGrade()
		if got != c.want {
			t.Errorf("for inputs %d/%d/%d expected %s got %s", c.a, c.e, c.es, c.want, got)
		}
	}
}

func TestPassFailMode(t *testing.T) {
	gc := NewGradeCalculatorWithPassFail(true)
	gc.AddGrade("asg", 60, Assignment)
	gc.AddGrade("ex", 60, Exam)
	gc.AddGrade("es", 60, Essay)
	if got := gc.GetFinalGrade(); got != "Pass" {
		t.Errorf("expected Pass; got %s", got)
	}

	gc2 := NewGradeCalculatorWithPassFail(true)
	gc2.AddGrade("asg", 50, Assignment)
	gc2.AddGrade("ex", 50, Exam)
	gc2.AddGrade("es", 50, Essay)
	if got := gc2.GetFinalGrade(); got != "Fail" {
		t.Errorf("expected Fail; got %s", got)
	}
}

func TestNoGradesReturnsF(t *testing.T) {
	gc := NewGradeCalculator()
	got := gc.GetFinalGrade()
	if got != "F" {
		t.Errorf("expected F when no grades present; got %s", got)
	}
}

func TestGradeTypeString(t *testing.T) {
	tests := []struct {
		gt       GradeType
		expected string
	}{
		{Assignment, "assignment"},
		{Exam, "exam"},
		{Essay, "essay"},
	}

	for _, tt := range tests {
		if got := tt.gt.String(); got != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, got)
		}
	}
}