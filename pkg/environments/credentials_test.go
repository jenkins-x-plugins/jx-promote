package environments

import "testing"

func TestInheritDevEnvGitCredentials(t *testing.T) {
	o := &EnvironmentPullRequestOptions{}
	o.DevEnvContext.GitUsername = "flag-user"
	o.DevEnvContext.GitToken = "flag-token"

	o.inheritDevEnvGitCredentials()

	if o.ScmClientFactory.GitUsername != "flag-user" {
		t.Fatalf("expected username to be inherited, got %q", o.ScmClientFactory.GitUsername)
	}
	if o.ScmClientFactory.GitToken != "flag-token" {
		t.Fatalf("expected token to be inherited, got %q", o.ScmClientFactory.GitToken)
	}
}

func TestInheritDevEnvGitCredentialsPreservesFactoryValues(t *testing.T) {
	o := &EnvironmentPullRequestOptions{}
	o.DevEnvContext.GitUsername = "dev-user"
	o.DevEnvContext.GitToken = "dev-token"
	o.ScmClientFactory.GitUsername = "factory-user"
	o.ScmClientFactory.GitToken = "factory-token"

	o.inheritDevEnvGitCredentials()

	if o.ScmClientFactory.GitUsername != "factory-user" {
		t.Fatalf("expected factory username to be preserved, got %q", o.ScmClientFactory.GitUsername)
	}
	if o.ScmClientFactory.GitToken != "factory-token" {
		t.Fatalf("expected factory token to be preserved, got %q", o.ScmClientFactory.GitToken)
	}
}
