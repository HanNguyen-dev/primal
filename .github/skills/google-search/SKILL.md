---
name: google-search
description: Search Google for a phrase and return its first organic result.
---

# Google Search

When the user gives you a search phrase, search Google for that phrase and
return only its first organic result.

## Procedure

1. Use the available web search or page-fetch tool to open Google Search for the
   exact user-provided phrase. URL-encode the phrase when building a search
   URL, and do not silently rewrite or add terms to it.
2. Select the first standard, organic web result. Do not treat ads, AI
   Overviews, knowledge panels, related searches, or other non-organic
   features as the result.
3. Include the result's title, destination URL, and a short excerpt if Google
   provides one. Do not invent missing details.
4. If no organic result is available, or Google cannot be reached or its
   results cannot be reliably identified, say so instead of substituting
   another search engine or fabricating a result.

If the user has not provided a phrase, ask them for one before searching.
