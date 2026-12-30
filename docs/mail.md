# Sending email

Prepare a message before calling Laravel's mail API so that template errors reach your application before delivery.

## Laravel for Go

Register `laravelmjml.Package{Options: mjml.Options{ValidationLevel: "strict"}}` in the application's packages. Retrieve the service with `laravelmjml.From(ctx)`. You can also use `laravelmjml.Service{}` on its own.

Use `FromMJML(subject, source, text)` for a trusted template. Pass an empty text string to let Laravel derive a plain-text alternative. For transactional mail, `FromTemplate` takes an `mjml.EmailTemplate` and supplies both bodies. Check the returned error before using the mailable with Laravel's mail API.

## Plain text and links

Provide the subject, heading, preheader, paragraphs, action label, URL and footer as plain strings. The template escapes text and attributes. An action needs an absolute HTTP or HTTPS URL. Restrict its destination in the application. Each theme field accepts a three- or six-digit hexadecimal color starting with a hash.

Use `Options.InlineStyles` to inline all head style blocks. Use `JuiceOptions.ExtraCSS` to replace the inline CSS. Set `SocialIconOrigin` to the HTTP or HTTPS directory containing the social icons. The compiler builds URLs and never downloads them.

## Command line

From the checkout run:

```sh
go run ./cmd/mjml -validation-level strict -o message.html message.mjml
go run ./cmd/mjml -validate message.mjml
go run ./cmd/mjml -include-root ./partials -minify - < message.mjml
```

The command reads stdin by default. It writes diagnostics to stderr. Validation exits with an error on diagnostics. Use `-json` for the tree and diagnostics, `-beautify` for indented output, and `-help` for the full list. Only enable includes for a trusted directory of regular template files.

The command also accepts the MJML include flags. In this example the input directory and the shared directory are separate roots. Relative extra roots start at the working directory.

```sh
mjml templates/message.mjml -s --config.allowIncludes true --config.includePath '["shared"]'
```

With these flags a denied name writes a comment to the output and a warning to stderr. Use `-include-root` for one explicit directory with an error on denial. File watching and glob expansion stay with the invoking tool.
