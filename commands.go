package main

func handleCommand(cmd string) []string {
	switch cmd {

	case "help":
		return []string{
			"about",
			"projects",
			"skills",
			"contact",
			"clear",
		}

	case "about":
		return []string{
			"Hi, I'm Vania Setia 👋",
			"BTech ECE @ IGDTUW",
			"Backend systems | Kafka | ML",
		}

	case "projects":
		return []string{
			"maker-checker",
			"fx-etl",
			"pneumonia-cnn",
		}

	case "skills":
		return []string{
			"Core CS Expertise:",
			"- Data Structures & Algorithms",
			"- Object-Oriented Programming (OOP)",
			"- Operating Systems",
			"- Computer Networks",
			"- Database Management Systems",
			"- Cloud Computing",
			"",
			"Programming Languages:",
			"- Java, C/C++, Python",
			"- SQL (MySQL)",
			"",
			"Backend & Systems:",
			"- Spring Boot, FastAPI",
			"- RESTful API design",
			"- Apache Kafka (event-driven architectures)",
			"- Relational & NoSQL databases (MySQL, MongoDB)",
			"",
			"Machine Learning & Data:",
			"- Convolutional Neural Networks (CNNs)",
			"- Scikit-learn, Pandas, NumPy",
			"- Data visualization with Streamlit",
			"- MATLAB (numerical & signal processing)",
			"",
			"Frontend:",
			"- React.js (component-based UI)",
			"",
			"DevOps & Tooling:",
			"- Git & GitHub",
			"- GitHub CI/CD",
			"- Docker",
			"- Bash & Linux",
			"- Postman",
			"- Google ADK",
		}

	case "contact":
		return []string{
			"github.com/vania-setia",
			"linkedin.com/in/vania-setia",
		}

	case "clear":
		return []string{}

	default:
		return []string{"Command not found. Type `help`"}
	}
}
