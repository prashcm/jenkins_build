pipeline {
    agent any

    stages {
        stage('Checkout') {
            steps {
                // Checkout the code from the repository
                checkout scm
            }
        }
        stage('Build') {
            steps {
                // Install Go and build the project
                bat 'go version'
                bat 'go build -o main.exe main.go'
            }
        }
        stage('Run') {
            steps {
                // Run the built Go application
                bat 'main.exe'
            }
        }
    }
}