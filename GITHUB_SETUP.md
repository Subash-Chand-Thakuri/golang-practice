# Pushing to GitHub - Step-by-Step Guide

## 🎯 Overview

This guide will help you:

1. Update your module name to use GitHub URL
2. Set up Git repository
3. Push to GitHub

---

## 📋 Prerequisites

- GitHub account (create one at https://github.com if you don't have one)
- Git installed on your system
- Your GitHub username

---

## 🚀 Step-by-Step Instructions

### Step 1: Create GitHub Repository

1. Go to https://github.com
2. Click the **"+"** icon → **"New repository"**
3. Repository name: `golang-practice` (or any name you prefer)
4. Description: "Go learning project - Task Manager API"
5. Choose: **Public** or **Private**
6. **DO NOT** initialize with README, .gitignore, or license (we already have these)
7. Click **"Create repository"**

**Note your repository URL:** `https://github.com/YOUR_USERNAME/golang-practice.git`

---

### Step 2: Update Module Name

You need to replace `golang-practice` with `github.com/YOUR_USERNAME/golang-practice`

**Option A: Use the helper script (Easiest)**

```bash
# Run the update script (see below)
./update_module_for_github.sh YOUR_USERNAME
```

**Option B: Manual update**

```bash
# 1. Update go.mod
go mod edit -module github.com/YOUR_USERNAME/golang-practice

# 2. Update all imports (find and replace)
# Replace: golang-practice
# With: github.com/YOUR_USERNAME/golang-practice

# 3. Run go mod tidy to verify
go mod tidy
```

---

### Step 3: Initialize Git Repository

```bash
# Navigate to project directory
cd /home/sucth/Programming/Projects/Golang-Practice

# Initialize git (if not already done)
git init

# Check git status
git status
```

---

### Step 4: Configure Git (If First Time)

```bash
# Set your name (use your GitHub username or real name)
git config --global user.name "Your Name"

# Set your email (use your GitHub email)
git config --global user.email "your.email@example.com"

# Verify
git config --list
```

---

### Step 5: Add Files to Git

```bash
# Add all files
git add .

# Check what will be committed
git status

# Commit the files
git commit -m "Initial commit: Go Task Manager project"
```

---

### Step 6: Connect to GitHub

```bash
# Add remote repository (replace YOUR_USERNAME with your GitHub username)
git remote add origin https://github.com/YOUR_USERNAME/golang-practice.git

# Verify remote
git remote -v
```

---

### Step 7: Push to GitHub

```bash
# Push to GitHub (first time)
git branch -M main
git push -u origin main
```

If prompted for credentials:

- **Username:** Your GitHub username
- **Password:** Use a **Personal Access Token** (not your GitHub password)
  - Create one at: https://github.com/settings/tokens
  - Select scope: `repo`

---

## 🔧 Helper Script

I've created a script to automate the module name update. See `update_module_for_github.sh`

**Usage:**

```bash
chmod +x update_module_for_github.sh
./update_module_for_github.sh YOUR_GITHUB_USERNAME
```

---

## ✅ Verification

After pushing, verify:

1. **Check GitHub:** Visit `https://github.com/YOUR_USERNAME/golang-practice`
2. **Test the code still works:**
   ```bash
   go mod tidy
   CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode=demo
   ```

---

## 🔄 If Something Goes Wrong

### Update Module Name Manually

```bash
# 1. Update go.mod
sed -i 's|module golang-practice|module github.com/YOUR_USERNAME/golang-practice|' go.mod

# 2. Update all Go files
find . -name "*.go" -type f -exec sed -i 's|golang-practice|github.com/YOUR_USERNAME/golang-practice|g' {} +

# 3. Run go mod tidy
go mod tidy
```

### Reset Git (If Needed)

```bash
# Remove git history and start fresh
rm -rf .git
git init
git add .
git commit -m "Initial commit"
```

---

## 📝 Files to Update

When changing module name, update imports in:

- ✅ `cmd/taskmanager/main.go`
- ✅ `internal/handlers/task_handler.go`
- ✅ `internal/services/task_service.go`
- ✅ `internal/services/task_service_test.go`
- ✅ `go.mod`

---

## 🎯 Quick Reference

```bash
# 1. Create repo on GitHub (via web interface)

# 2. Update module name
./update_module_for_github.sh YOUR_USERNAME

# 3. Initialize git
git init
git add .
git commit -m "Initial commit"

# 4. Connect to GitHub
git remote add origin https://github.com/YOUR_USERNAME/golang-practice.git

# 5. Push
git branch -M main
git push -u origin main
```

---

## 💡 Tips

1. **Use Personal Access Token** instead of password for authentication
2. **Test locally** after updating module name before pushing
3. **Add a good README** - your current README.md is already great!
4. **Use meaningful commit messages**
5. **Consider adding a LICENSE file** if making it public

---

## 🆘 Troubleshooting

### Error: "remote origin already exists"

```bash
git remote remove origin
git remote add origin https://github.com/YOUR_USERNAME/golang-practice.git
```

### Error: "authentication failed"

- Use Personal Access Token instead of password
- Create token: https://github.com/settings/tokens

### Error: "module path mismatch"

```bash
go mod tidy
```

### Code doesn't compile after module name change

```bash
# Clean and rebuild
go clean -modcache
go mod tidy
go build ./...
```

---

## 📚 Next Steps After Pushing

1. **Add a LICENSE file** (MIT, Apache 2.0, etc.)
2. **Add topics/tags** on GitHub for discoverability
3. **Add a GitHub Actions workflow** for CI/CD (optional)
4. **Create releases** when you have stable versions
5. **Add badges** to README (build status, Go version, etc.)

---

Good luck! 🚀
