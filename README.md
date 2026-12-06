# Laelia Static Site Generator

## Usage

```bash
lia <src-dir> -o <build-dir>
```

### Directory structure

The default structure expected for the source directory looks as follows.

```bash
|- pages/
|  |- index.md
|  |- info.md
|  |- blog/
|     |- index.md
|     |- welcome.md
|     |- laelia.md
|- templates/
|  |- blog.gohtml
|  |- document.gohtml
|  |- layout.gohtml
|- static/
   |- stylesheets/
   |  |- main.css
   |- images/
   |  |- favicon.png
   |  |- header.png
   |- other_interesting_things/
```

This will translate to the following.

```bash
|- index.html
|- info.html
|- blog/
|  |- index.html
|  |- welcome.html
|  |- laelia.html
|- stylesheets/
|  |- main.css
|- images/
|  |- header.png
|  |- contact.png
|- other_interesting_things/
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
