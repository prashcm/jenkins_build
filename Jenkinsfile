pipeline {
    agent any

    parameters{
        choice(name: 'version', choices: ['1.0.0','1.1.0','1.2.0'],description:'')
        booleanParam(name : "executebuild", defaultValue: true, description:'')
    }
    stages {
        stage('Checkout') {
            steps {
                // Checkout the code from the repository
                checkout scm
            }
        }
        stage('Build') {
            when{
                expression { params.executebuild }
            }
            steps {
                // Install Go and build the project
                bat 'echo Version is %version%'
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