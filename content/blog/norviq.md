---
title: "Introducing Norviq: a portfolio tracker with your spending in it"
summary: "Norviq keeps your holdings, the reasons you bought them and your monthly spending in one place, on the web and iPhone."
category: Building in Public
date: "2026-12-24"
---

[Norviq](https://norviq.org) is a portfolio tracker for people who hold stocks and ETFs and want to remember why they bought them. It runs on the web and on [iPhone](https://apps.apple.com/pt/app/norviq/id6765849578?l=en-GB). I started it under the name StockPlan, and I use it every day.

## What it does

**It explains a move.** Norviq shows which of your holdings moved your portfolio today, next to the price action, news and sentiment around them.

**It keeps your reasons.** Each position can hold a thesis, its risks and catalysts, and a base, bear and bull target. When the price drops, you can read what you thought before it did.

**It includes your spending.** Expenses, budgets and scanned receipts sit beside the portfolio, so the money you invest and the money you spend are in the same picture.

**It answers questions.** The built-in assistant, Q, works from your own holdings and budget. With Pro you can also connect Claude, ChatGPT or another MCP client, using access you can revoke at any time.

## Getting your data in

I built CSV import before any broker connection. That let me test the data model early, without broker logins or rate limits, and it works with any broker that exports a CSV.

You can now also upload screenshots from Interactive Brokers, DEGIRO, Trading 212 or Revolut. Norviq reads the positions and shows you every row, and nothing is saved until you confirm it.

## What it runs on

The first version was Swift from end to end: a Vapor backend and a SwiftUI app. The app is still SwiftUI. The backend is now Go with PostgreSQL and Redis, and the web app is SvelteKit.

The backend had 693 routes when I moved it, so I did not switch them all at once. The Go service took all the traffic and passed anything it did not handle yet to the old one. To check a route, I sent the same request to both backends and compared the answers. The last routes moved on 30 October 2026, and nobody had to update the app.

## What it does not do

Norviq does not place trades or move money, and nothing in it is investment advice. Screenshot reading can get a number wrong, which is why the confirm step stays.

The core is free: holdings, watchlists, CSV import and expenses. Pro adds the deeper research and planning tools. You can [create an account on the web](https://norviq.org) or read the [case study](/projects/norviq).
