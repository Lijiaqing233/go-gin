package grades

func init() {
	students = Students{
		{
			ID:        1,
			FirstName: "John",
			LastName:  "Smith",
			Grades: []Grade{
				{Title: "Math Midterm", Type: GradeExam, Score: 92.5},
				{Title: "Math Chapter 1 Quiz", Type: GradeQuiz, Score: 88.0},
				{Title: "Math Unit Test", Type: GradeTest, Score: 95.0},
			},
		},
		{
			ID:        2,
			FirstName: "Emma",
			LastName:  "Johnson",
			Grades: []Grade{
				{Title: "English Final Exam", Type: GradeExam, Score: 87.5},
				{Title: "Vocabulary Quiz", Type: GradeQuiz, Score: 90.0},
				{Title: "Grammar Test", Type: GradeTest, Score: 85.5},
				{Title: "Reading Comprehension Quiz", Type: GradeQuiz, Score: 92.0},
			},
		},
		{
			ID:        3,
			FirstName: "Michael",
			LastName:  "Williams",
			Grades: []Grade{
				{Title: "Physics Final", Type: GradeExam, Score: 78.0},
				{Title: "Newton's Laws Test", Type: GradeTest, Score: 82.5},
				{Title: "Energy Quiz", Type: GradeQuiz, Score: 91.0},
			},
		},
		{
			ID:        4,
			FirstName: "Sophia",
			LastName:  "Brown",
			Grades: []Grade{
				{Title: "Chemistry Midterm", Type: GradeExam, Score: 96.0},
				{Title: "Periodic Table Quiz", Type: GradeQuiz, Score: 94.5},
				{Title: "Stoichiometry Test", Type: GradeTest, Score: 98.0},
				{Title: "Acids and Bases Quiz", Type: GradeQuiz, Score: 93.5},
			},
		},
		{
			ID:        5,
			FirstName: "James",
			LastName:  "Davis",
			Grades: []Grade{
				{Title: "History Final Exam", Type: GradeExam, Score: 88.5},
				{Title: "World War II Test", Type: GradeTest, Score: 85.0},
			},
		},
		{
			ID:        6,
			FirstName: "Olivia",
			LastName:  "Martinez",
			Grades: []Grade{
				{Title: "Biology Midterm", Type: GradeExam, Score: 91.0},
				{Title: "Cell Structure Quiz", Type: GradeQuiz, Score: 89.5},
				{Title: "Genetics Test", Type: GradeTest, Score: 93.0},
				{Title: "Ecology Quiz", Type: GradeQuiz, Score: 87.0},
			},
		},
		{
			ID:        7,
			FirstName: "William",
			LastName:  "Garcia",
			Grades: []Grade{
				{Title: "Computer Science Final", Type: GradeExam, Score: 95.5},
				{Title: "Algorithms Quiz", Type: GradeQuiz, Score: 97.0},
				{Title: "Data Structures Test", Type: GradeTest, Score: 94.0},
			},
		},
		{
			ID:        8,
			FirstName: "Ava",
			LastName:  "Rodriguez",
			Grades: []Grade{
				{Title: "Spanish Final Exam", Type: GradeExam, Score: 90.0},
				{Title: "Verb Conjugation Quiz", Type: GradeQuiz, Score: 88.5},
				{Title: "Grammar Test", Type: GradeTest, Score: 92.5},
				{Title: "Vocabulary Quiz", Type: GradeQuiz, Score: 91.0},
			},
		},
		{
			ID:        9,
			FirstName: "Ethan",
			LastName:  "Wilson",
			Grades: []Grade{
				{Title: "Geography Midterm", Type: GradeExam, Score: 84.0},
				{Title: "Map Skills Quiz", Type: GradeQuiz, Score: 86.5},
				{Title: "Climate Test", Type: GradeTest, Score: 82.0},
			},
		},
		{
			ID:        10,
			FirstName: "Isabella",
			LastName:  "Anderson",
			Grades: []Grade{
				{Title: "Art History Final", Type: GradeExam, Score: 93.5},
				{Title: "Renaissance Quiz", Type: GradeQuiz, Score: 95.0},
				{Title: "Modern Art Test", Type: GradeTest, Score: 91.5},
				{Title: "Impressionism Quiz", Type: GradeQuiz, Score: 94.0},
			},
		},
	}
}
