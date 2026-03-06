# Publish go-minweb to GitHub / Публикация на GitHub

## English

**1. Create a new repository on GitHub**

- Go to https://github.com/new
- Repository name: **go-minweb**
- Description (optional, paste one of these):
  - `Minimal web layer for Go: routing, middleware, validation on top of net/http. No extra deps.`
  - Or in Russian: `Минимальный веб-слой для Go: роутинг, middleware, валидация поверх net/http. Без доп. зависимостей.`
- Choose **Public**
- Do **not** add README, .gitignore, or license (they already exist in this folder)
- Create repository

**2. Push this folder**

In the folder that contains `go.mod` (the `minweb` folder in your project):

```bash
cd path/to/minweb
git init
git add .
git commit -m "Initial commit: go-minweb"
git branch -M main
git remote add origin https://github.com/Kystof91/go-minweb.git
git push -u origin main
```

If your GitHub username is not `Kystof91`, replace it in the remote URL and in `go.mod` / import paths.

**3. Make repo public**

Settings → General → Danger Zone → Change repository visibility → Public.

---

## Русский

**1. Создать репозиторий на GitHub**

- Откройте https://github.com/new
- Имя репозитория: **go-minweb**
- Описание (по желанию):
  - `Minimal web layer for Go: routing, middleware, validation on top of net/http. No extra deps.`
  - Или по-русски: `Минимальный веб-слой для Go: роутинг, middleware, валидация поверх net/http. Без доп. зависимостей.`
- Выберите **Public**
- README, .gitignore и лицензию не добавляйте — они уже есть в этой папке
- Создайте репозиторий

**2. Загрузить код**

В папке, где лежит `go.mod` (папка `minweb` в вашем проекте):

```bash
cd путь/до/minweb
git init
git add .
git commit -m "Initial commit: go-minweb"
git branch -M main
git remote add origin https://github.com/Kystof91/go-minweb.git
git push -u origin main
```

Если ваш логин GitHub не `Kystof91`, замените его в URL и в `go.mod` / импортах.

**3. Сделать репозиторий публичным**

Settings → General → Danger Zone → Change repository visibility → Public.
