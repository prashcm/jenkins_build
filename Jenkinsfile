pipeline {
    agent any

    environment {
        IMAGE  = 'prashanthcm/myapp'
        TAG    = "${env.GIT_COMMIT.take(7)}"
    }

    stages {
        stage('Build and test') {
            steps {
                bat 'go version'
                bat 'go build -o main.exe .'
                bat 'go vet ./...'
            }
        }

        stage('Build image') {
            steps {
                bat 'docker version'
                bat 'docker build -t %IMAGE%:%TAG% .'
            }
        }

        stage('Push image') {
            when { branch 'main' }
            steps {
             withCredentials([usernamePassword(credentialsId: 'dockerhub-creds',
                usernameVariable: 'DH_USER', passwordVariable: 'DH_PASS')]) {
                powershell '''
                $ErrorActionPreference = "Stop"
                $env:DH_PASS | docker login -u $env:DH_USER --password-stdin
                if ($LASTEXITCODE -ne 0) { throw "docker login failed" }
                docker push "$($env:IMAGE):$($env:TAG)"
                if ($LASTEXITCODE -ne 0) { throw "docker push failed" }
               '''
               }
            }
        }
        
        stage('Update config repo') {
            when { branch 'main' }
            steps {
                withCredentials([usernamePassword(credentialsId: 'github-pat',
                        usernameVariable: 'GH_USER', passwordVariable: 'GH_TOKEN')]) {
                    powershell '''
                        if (Test-Path config) { Remove-Item -Recurse -Force config }
                        git clone "https://$($env:GH_USER):$($env:GH_TOKEN)@github.com/prashcm/jenkins-gitops-config.git" config
                        Set-Location config
                        $f = "apps/myapp/deployment.yaml"
                        (Get-Content $f) -replace "image:\\s*prashanthcm/myapp:.*", "image: $($env:IMAGE):$($env:TAG)" | Set-Content $f
                        git config user.email "jenkins@local"
                        git config user.name "jenkins"
                        git commit -am "Deploy myapp $($env:TAG)"
                        git push
                    '''
                }
            }
        }
    }

    post {
        always { bat 'docker logout' }
    }
}