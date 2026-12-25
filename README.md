# Laelia Static Site Generator

## Usage

To generate a site from a source directory call:

```bash
laelia generate <src-dir> -o <build-dir>
```

For development you may need a webserver for static files, e.g. to resolve file paths correctly.
If you need to serve you build directory call:

```bash
laelia serve -d <build-dir>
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

The contents of the `static` directory will be copied without modification into the build directory.
`templates` contains all the go templates used for the pages.
All of the pages to be rendered live in the `pages` directory.
They are `.md` files and may include additional information inside a frontmatter block.

### Frontmatter

Inside a page's frontmatter you will want to include at least a list of templates to use for the page.
Apart from the templates you can add whatever data is necessary to render the templates of that page.
For example, if your `document.gohtml` template looks like this:

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <title>{{ .title }}</title>
  </head>

  <body>
    <h1>{{ .greeting }}</h1>

    <main>{{ .content }}</main>
  </body>
</html>
```

The template relies on `greeting`, `title` and `content` to be defined.
The values for `greeting` and `title` must be provided inside the frontmatter of any page that uses the template.
The value for `content` is simply the content of the markdown file.
It will be converted into HTML.
So the `content` slot inside a template simply tells the template where to render the actual contents of the page.

A complete page file may look like this:

```md
---
templates:
  - document.gohtml
greeting: Hello World!
title: My Blog
---

## Welcome to my Blog!

Here, I share all the intelligent things I've always wanted to tell everyone.
```

For a complete example refer to the `example` directory.
