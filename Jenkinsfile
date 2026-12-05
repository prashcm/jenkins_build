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
                sh 'go version'
                sh 'go build -o main main.go'
            }
        }
        stage('Run') {
            steps {
                // Run the built Go application
                sh './main'
            }
        }
    }
}