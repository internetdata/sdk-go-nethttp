# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff.

## 2.1.1 - 2026-12-30

### Features

- Require internetdata v3.10.0: account calls, more crawlers, a %40 password kept unprinted ([`1cc3f79`](https://github.com/internetdata/sdk-go-nethttp/commit/1cc3f79b04301c7ce4ea4928f038ea5f87fe97e1))

## 2.1.0 - 2026-12-29

### Features

- Require internetdata v3.9.0: addresses with a port, three more crawlers ([`a396848`](https://github.com/internetdata/sdk-go-nethttp/commit/a3968489a719f36f975d3c5cd57dea1b9aeecac0))

### Fixes

- Hide the API key when Options are printed ([`e1d1e90`](https://github.com/internetdata/sdk-go-nethttp/commit/e1d1e90ba5d8da39581b229308213da66f06e7fb))

## 2.0.13 - 2026-12-28

### Features

- Require internetdata v3.8.0: proxy match, five more crawlers, safer redirects ([`1189fdb`](https://github.com/internetdata/sdk-go-nethttp/commit/1189fdb1392c2eeb8374fb410cdd26a818335cca))

## 2.0.12 - 2026-12-27

### Fixes

- Require internetdata v3.7.1: four more crawlers' names, a silent zoned 404 and no @ path in errors ([`cda1813`](https://github.com/internetdata/sdk-go-nethttp/commit/cda18131a2c4b180a2a67a4f7af1be668e6b4e86))

## 2.0.11 - 2026-12-26

### Features

- Require internetdata v3.7.0: a wrong base URL is logged, and a crawler whose agent was withheld can be told apart ([`e8bab6d`](https://github.com/internetdata/sdk-go-nethttp/commit/e8bab6d974fccb313b2a8f151dd15c64fa544232))

## 2.0.10 - 2026-12-24

### Features

- Require internetdata v3.6.0: a refused key and a failed lookup are logged, and a long User-Agent no longer gets past a block ([`d132e69`](https://github.com/internetdata/sdk-go-nethttp/commit/d132e69f6ed4da5613abea4511f42fec74942d2a))

## 2.0.9 - 2026-12-23

### Fixes

- Require internetdata v3.5.2: a non-public client address is warned of once, and a term no answer can match is refused ([`f57a026`](https://github.com/internetdata/sdk-go-nethttp/commit/f57a0261466703f9d83d7748698e89294c721935))

## 2.0.8 - 2026-12-21

### Fixes

- Require internetdata v3.5.1: a NaN bound is refused when built, and allowBots sends the User-Agent of 19 more named crawlers ([`89345cb`](https://github.com/internetdata/sdk-go-nethttp/commit/89345cbd105bcf69d15087874079a6961fad43e9))

## 2.0.7 - 2026-12-16

### Features

- Require internetdata v3.5.0: is_place and place ([`f7c6048`](https://github.com/internetdata/sdk-go-nethttp/commit/f7c60489bafd6713f4e5bbf2e3ea8df04e6b4140))

## 2.0.6 - 2026-12-11

### Features

- Require internetdata v3.4.0: allowBots sends the User-Agent of 19 more named crawlers ([`516b1bc`](https://github.com/internetdata/sdk-go-nethttp/commit/516b1bc6ae33a6dca648b9ee9be516040135804b))

## 2.0.5 - 2026-12-08

### Fixes

- Require internetdata v3.3.1: allowBots sends the User-Agent of 36 more named crawlers ([`f6d4fc1`](https://github.com/internetdata/sdk-go-nethttp/commit/f6d4fc19fa90f5b170caf6f00317422ac05fa198))

## 2.0.4 - 2026-12-07

### Features

- Require internetdata v3.3.0: a spent quota's 429 is logged once a minute ([`0cead4f`](https://github.com/internetdata/sdk-go-nethttp/commit/0cead4ffdee802c4b89381065a84caab362df61d))

## 2.0.3 - 2026-12-06

### Fixes

- Require internetdata v3.2.1: an empty Bound constrains nothing, and an OAuth list entry that is null is refused ([`7c66feb`](https://github.com/internetdata/sdk-go-nethttp/commit/7c66febb5ea99123ec3ef11f48cdd8ab09d3e739))

## 2.0.2 - 2026-12-05

### Features

- Require internetdata v3.2.0: is_ispproxy and ispproxy ([`f2f9c1c`](https://github.com/internetdata/sdk-go-nethttp/commit/f2f9c1c2633b8a8c8f28334b5ffed0180401549d))

### Fixes

- Read every X-Forwarded-For line as one list ([`ea86cc5`](https://github.com/internetdata/sdk-go-nethttp/commit/ea86cc5152968056096b41a604f1ef3fc1d428d1))
- Docs: a free key answers the basics on its quota ([`e71f4bc`](https://github.com/internetdata/sdk-go-nethttp/commit/e71f4bced8a54b9534cc912c8793b0294a8108ac))

## 2.0.1 - 2026-12-03

### Features

- Require internetdata v3.1.0: reverse_ip, reverse_asn, reverse_ns, reverse_mx and a domain's company ([`9a46b87`](https://github.com/internetdata/sdk-go-nethttp/commit/9a46b87e63196ad3a7082f958b37d16352437af4))

## 2.0.0 - 2026-11-29

### Breaking changes

- Require internetdata v3.0.0: a capped lookup fails open and is logged ([`8c032bb`](https://github.com/internetdata/sdk-go-nethttp/commit/8c032bb036f0b51035cf416d4a25a72e810d6b01))
- Move to the /v2 module path, with the eight service flags, the AS's type, the company and the abuse contact reading nil when an answer leaves them out ([`8c032bb`](https://github.com/internetdata/sdk-go-nethttp/commit/8c032bb036f0b51035cf416d4a25a72e810d6b01))

## 1.1.5 - 2026-11-29

### Features

- Require internetdata v2.21.0: an answer without company or abuse is read, each reading empty ([`d2a14d6`](https://github.com/internetdata/sdk-go-nethttp/commit/d2a14d64f18dd287c1b6197157ddd7968313a03b))

### Fixes

- README: what a lookup without a key answers ([`261aa3b`](https://github.com/internetdata/sdk-go-nethttp/commit/261aa3b0e3825d09cfd5f6d304eba494f7790c5b))

## 1.1.4 - 2026-11-28

### Fixes

- Require internetdata v2.20.1: a cache TTL under 100ns is refused instead of crashing ([`1879121`](https://github.com/internetdata/sdk-go-nethttp/commit/18791214aea0047602bee60427b6032034ac4710))

## 1.1.3 - 2026-11-28

### Features

- Require internetdata v2.20.0: AllowBots sends only a crawler's User-Agent, at most four an address ([`8c6d4ff`](https://github.com/internetdata/sdk-go-nethttp/commit/8c6d4ffea6a4da8f575965d4c1336b540f52c10e))

## 1.1.2 - 2026-11-26

### Features

- Require internetdata v2.19.0: a keyless answer without the bot, carrier, satellite and service flags ([`050854c`](https://github.com/internetdata/sdk-go-nethttp/commit/050854c30daef51022be4060511b073716a239b1))

## 1.1.1 - 2026-11-26

### Fixes

- Require internetdata v2.18.1: a user agent refused on the AS and domain lookups ([`f03552b`](https://github.com/internetdata/sdk-go-nethttp/commit/f03552bb0a9c94c0f34a5b7b07de117dc02ca6b1))

## 1.1.0 - 2026-11-25

### Features

- Require internetdata v2.18.0: a visitor's user agent, and AllowBots in the core ([`277c896`](https://github.com/internetdata/sdk-go-nethttp/commit/277c896ba2acc881be60de4d3b955dbfa87e6be0))
- AllowBots: send the visitor's user agent, and let a verified crawler through ([`4995c9d`](https://github.com/internetdata/sdk-go-nethttp/commit/4995c9dbcdc2061544bd54f8c3f67ccea9d66c71))

## 1.0.13 - 2026-11-24

### Features

- Require internetdata v2.17.0: a condition on a list member matches any element ([`b1e8043`](https://github.com/internetdata/sdk-go-nethttp/commit/b1e80438c3e246dc3f71f456ab3f567cdcca6fb1))

## 1.0.12 - 2026-11-23

### Fixes

- Require internetdata v2.16.2, on spec 2026.11.22 ([`50c3737`](https://github.com/internetdata/sdk-go-nethttp/commit/50c37379c3aa7f6982e971db0ff0d50ae5eb5805))

## 1.0.11 - 2026-11-23

### Fixes

- Require internetdata v2.16.1, which refuses an AS without its country or RPKI status ([`76e56d4`](https://github.com/internetdata/sdk-go-nethttp/commit/76e56d4e9a360e5c759e310305efc37313771d3c))

## 1.0.10 - 2026-11-22

### Features

- Require internetdata v2.16.0, which reads is_bot and the bot row ([`fbe72ce`](https://github.com/internetdata/sdk-go-nethttp/commit/fbe72ced52b76743ae0d8441ba0af6ffd514c4ca))
- README: a condition on is_bot, which works on every plan ([`55be069`](https://github.com/internetdata/sdk-go-nethttp/commit/55be069894e69bb42158f9e8768129a369c553f2))

## 1.0.9 - 2026-11-20

### Fixes

- Say rate limit where the docs named a per-minute one ([`cb15e80`](https://github.com/internetdata/sdk-go-nethttp/commit/cb15e803e1257b78ea27b942cafc4043bd0a23bd))

## 1.0.8 - 2026-11-20

### Fixes

- Require internetdata v2.15.0: a paid domain answer's hosting, co-hosted domains, home page, redirects and backlinks ([`afaab20`](https://github.com/internetdata/sdk-go-nethttp/commit/afaab20fc63c19d0071f434d1f23ff67a105f825))

## 1.0.7 - 2026-11-20

### Fixes

- Require internetdata v2.14.3: the spec re-pinned to 2026.11.20 ([`e7f4e8e`](https://github.com/internetdata/sdk-go-nethttp/commit/e7f4e8e556b2e765f9bc39e89f738ff0b9ff9b99))

## 1.0.6 - 2026-11-19

### Fixes

- Require internetdata v2.14.2: a reduced answer is cached a minute at most ([`206586c`](https://github.com/internetdata/sdk-go-nethttp/commit/206586c65819edd588760639369d8e87c0858945))

## 1.0.5 - 2026-11-18

### Fixes

- Require internetdata v2.14.1: the spec as republished ([`864ede8`](https://github.com/internetdata/sdk-go-nethttp/commit/864ede80a19b304fbb4785bf7c0007cfef87bcc2))

## 1.0.4 - 2026-11-17

### Features

- Require internetdata v2.14.0: cap_reached on a paid answer past its overage cap ([`6f72b57`](https://github.com/internetdata/sdk-go-nethttp/commit/6f72b57fa251d60169eed70885de5722ca67910c))

## 1.0.3 - 2026-11-16

### Features

- Require internetdata v2.13.0: an AS's rank, neighbors and hosted domains ([`fc2dd6d`](https://github.com/internetdata/sdk-go-nethttp/commit/fc2dd6d7c7c8d89b0bc04c601e2673e4f42e3a65))

## 1.0.2 - 2026-11-15

### Features

- Require internetdata v2.12.0: hosted_domains lists its 10 most popular domains ([`1a76e0a`](https://github.com/internetdata/sdk-go-nethttp/commit/1a76e0a40332f7168c932fee93a9b831ee931f91))

## 1.0.1 - 2026-11-14

### Fixes

- Require internetdata v2.11.1: a 403 can mean the key lacks the ip.lookup scope ([`fbbd6cb`](https://github.com/internetdata/sdk-go-nethttp/commit/fbbd6cb6217c6d74a3f9798414825f34bb2abe45))

## 1.0.0 - 2026-11-14

### Features

- Attach the visitor's InternetData record to every request's context, read with `FromContext`: the location, the network and the company behind the address, and the anonymity and hosting flags your plan serves ([`61ef6e7`](https://github.com/internetdata/sdk-go-nethttp/commit/61ef6e785dd05a9e4c196f1cbad2a63ac39bde49))
- Refuse a request with a `BlockCondition` written in the shape of a result, by country, network type, anonymity or any other member, with 403 or an `OnBlocked` of your own ([`61ef6e7`](https://github.com/internetdata/sdk-go-nethttp/commit/61ef6e785dd05a9e4c196f1cbad2a63ac39bde49))
- Choose where the client address comes from: the socket peer by default, `XFFIPSelector`, `HeaderIPSelector` for a header your edge writes, or a function of your own ([`61ef6e7`](https://github.com/internetdata/sdk-go-nethttp/commit/61ef6e785dd05a9e4c196f1cbad2a63ac39bde49))
- Fail open on any lookup failure unless `FailClosed` is set, with a 2500 ms bound, no retry and a cache per middleware by default ([`61ef6e7`](https://github.com/internetdata/sdk-go-nethttp/commit/61ef6e785dd05a9e4c196f1cbad2a63ac39bde49))
