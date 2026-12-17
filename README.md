# obelhe.github.io

My personal website. `main.go` turns the Markdown files in `content/` into a static site in `public/`.

Preview at http://localhost:8080 (refresh the page to see your edits):

```bash
go run . -serve
```

## Add a project

Create `content/projects/my-project.md`. It will appear at `/projects/my-project/` and on the projects page.

```markdown
---
title: My project
thumbnail: /contents/images/thumbnails/my-project.jpg
order: 5
---
Write the page here in Markdown. HTML works too.
```

- `order`: higher numbers come first on the projects page.
- `thumbnail`: 600x400 images match the existing ones.
- `layout: soon`: shows the "Coming Soon" page. Remove this line once the project is written.
- `heading` and `caption`: optional, for when the page heading or the text under the thumbnail should differ from `title`.

## Where things are

- `content/`: the text of each page
- `templates/`: page HTML, with the header, menu and footer in `base.html`
- `static/`: files copied as they are, including `style.css`, images and the CV

Pushing to `master` builds and deploys the site with GitHub Actions. In the repository's settings, **Pages > Source** must be set to **GitHub Actions**.
