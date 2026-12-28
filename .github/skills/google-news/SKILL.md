---
name: google-news
description: Get the first news story shown on Google News' front page.
---

# Google News Front Page

When the user asks for front-page news, open Google News and return only the
first news story shown on its front page.

## Procedure

1. Use the available page-fetch tool to open `https://news.google.com/`.
2. Select the first news story displayed in the main front-page feed, not a
   section heading, advertisement, or navigation link.
3. Include the story's headline, publisher, publication time, destination URL,
   and a short excerpt when available. Do not invent missing details.
4. If Google News cannot be reached or its first story cannot be reliably
   identified, say so instead of substituting another source or fabricating a
   story.
