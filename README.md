# Laelia Static Site Generator

## Usage

```bash
laelia <src-dir> -o <build-dir>
```

### Directory structure

The default structure expected for the source directory looks as follows.

```bash
.
├── pages
│   ├── blog
│   │   ├── first_article.md
│   │   ├── index.md
│   │   └── second_article.md
│   ├── index.md
│   └── info.md
├── static
│   ├── images
│   │   ├── background.png
│   │   └── favicon.ico
│   ├── other_interesting_things
│   │   └── hello_world.js
│   └── stylesheets
│       └── style.css
└── templates
    ├── blog.html
    ├── document.html
    └── page.html
```

This will translate to the following.

```bash
.
├── blog
│   ├── first_article.html
│   ├── index.html
│   └── second_article.html
├── images
│   ├── background.png
│   └── favicon.ico
├── index.html
├── info.html
├── other_interesting_things
│   └── hello_world.js
└── stylesheets
    └── style.css
```

The contents of the `static` directory will be copied without modification into the build.
`templates` contains all the go templates used for the pages.
All of the pages to be rendered live in the `pages` directory.
They are `.md` files and may include additional information inside a frontmatter block.

### Frontmatter

Inside a page file's frontmatter you will want to include at least a list of templates to use to render the page.
The order of the templates doesn't matter.
Apart from the templates you can add whatever data is necessary to render the templates of that page.
For example, if your `document.gohtml` template looks like this:

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <title>{{ .Title }}</title>
  </head>

  <body>
    <h1>{{ .Greeting }}</h1>

    <main>{{ .Content }}</main>
  </body>
</html>
```

The template relies on `Greeting`, `Title` and `Content` to be defined.
The values for `Greeting` and `Title` must be provided inside the frontmatter of any page that uses the template.
The value for `Content` is simply an HTML representation of the content of the markdown file.
So the `Content` slot inside a template simply tells the template where to render the actual contents of the page.

A complete page file may look like this:

```md
---
Templates:
  - document.gohtml
Greeting: Hello World!
Title: My Blog
---

## Welcome to my Blog!

Here, I share all the intelligent things I've always wanted to tell everyone.
```

For a complete example refer to the `example` directory.
