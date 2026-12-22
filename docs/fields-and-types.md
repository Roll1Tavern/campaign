# Campaign: fields and types

Campaign stores everything that changes during play, in 13 tables: the campaign, each character's progress, their stats, their inventory, homebrew content, monsters, combats and the story the DM builds.

## How it works

1. **When joining a campaign**, the character's class, spells, features, languages, additional actions, stats and gear are copied. From then on only the copy changes, so the same character can play several campaigns at once.
2. **Homebrew content** lives in the campaign where it was created and does not touch the Compendium.
3. **Default monsters** live in `MonsterTemplates`. If the DM edits one, a copy is created in `CampaignMonsters` and the template stays the same.
4. **When a monster is put into combat**, its values at that moment are stored. Editing the sheet afterwards does not change an ongoing fight.

Because official and homebrew content are mixed, almost every reference that can point to either one carries `Origin`, which says where to look it up. Where it doesn't, as in `ToolProf`, `ConcentratingOn` or inside `Data`, the ID is enough: if it starts with `hb_`, it is homebrew.

## Campaign and characters

### Campaigns

| Field         | Type       | Stores                                                     | Example                    |
| ------------- | ---------- | ---------------------------------------------------------- | -------------------------- |
| `ID`          | `string`   | PK                                                         | `"camp_002"`               |
| `Name`        | `string`   | Campaign name                                              | `"La corona rota"`         |
| `Description` | `string`   | Summary or setting                                         | `"Un reino sin rey…"`      |
| `DMUserID`    | `string`   | User who runs it; the only one who edits monsters and homebrew content | `"user_001"`   |
| `Players`     | `string[]` | Users who play                                             | `["user_002", "user_003"]` |
| `Status`      | `string`   | Campaign status                                            | `"active"`                 |
| `CreatedAt`   | `datetime` | Creation date                                              | `"2026-12-19T20:00:00Z"`   |

### CampaignCharacters

The key is `CampaignID` + `CharacterID`. The owner, name, lore, species and background are not copied: they are read from Characters.

If the character uses a homebrew species or background in this campaign, it is stored in `Species` or `Background` and replaces the one in Characters. Its stats and starting features are built from that choice, which is made when joining and doesn't change afterwards.

| Field               | Type       | Stores                                                                                                       | Example                                                                                  |
| ------------------- | ---------- | ------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| `CampaignID`        | `string`   | PK, → Campaigns                                                                                              | `"camp_002"`                                                                             |
| `CharacterID`       | `string`   | PK, → Characters                                                                                             | `"pj_001"`                                                                               |
| `Status`            | `string`   | Whether the character is still playing                                                                       | `"active"`                                                                               |
| `XP`                | `int`      | Accumulated experience                                                                                       | `900`                                                                                    |
| `Species`           | `object?`  | → CustomContent; homebrew species and its lineage, if any. `null` if it uses the one in Characters           | `{ "ID": "hb_91c2", "Lineage": null }`                                                   |
| `Background`        | `string?`  | → CustomContent; homebrew background. `null` if it uses the one in Characters                                | `"hb_4d10"`                                                                              |
| `Classes`           | `object[]` | Classes with their level and subclass; more than one if multiclassed. The character's level is the sum of these levels | `[{ "Origin": "compendium", "ID": "fighter", "Level": 3, "Subclass": "champion" }]` |
| `CurrentHealth`     | `int`      | Remaining HP                                                                                                 | `22`                                                                                     |
| `TempHealth`        | `int`      | Temporary HP                                                                                                 | `0`                                                                                      |
| `DeathSaves`        | `object`   | Death saving throws                                                                                          | `{ "Successes": 0, "Failures": 0 }`                                                      |
| `Conditions`        | `string[]` | Active conditions                                                                                            | `["poisoned"]`                                                                           |
| `Languages`         | `string[]` | Languages spoken                                                                                             | `["common", "dwarvish"]`                                                                 |
| `Features`          | `object[]` | Starting features plus the ones gained, where each comes from and what was chosen                            | `[{ "Origin": "compendium", "Source": "subclass", "ID": "improved-critical", "Choice": [] }]` |
| `FeatureUses`       | `object`   | Spent uses of each feature or feat; the maximum comes from `UsesByLevel`                                     | `{ "second-wind": 1 }`                                                                   |
| `AdditionalActions` | `object[]` | The character's own actions, in the Action format: the ones copied from Characters plus the ones added in this campaign. The backend builds the rest | `[{ "Name": "…", "Kind": "action", "Damage": [], "Description": "…" }]` |
| `Spells`            | `object[]` | Known spells and which are prepared: `{ "Origin": "compendium", "ID": "sleep", "Prepared": true }`; empty if the character doesn't cast | `[]`                                       |
| `SpellSlotsUsed`    | `int[]`    | Spent slots, from level 1 up, like `[1, 0]`; empty if the character doesn't cast                             | `[]`                                                                                     |
| `ConcentratingOn`   | `string?`  | Spell being concentrated on, like `"sleep"`; `null` if none                                                  | `null`                                                                                   |

The total number of slots comes from `Classes.SpellSlotsByLevel`; if the character has more than one spellcasting class, it comes from the official multiclass table. The total level is the sum of each class's level. AC, initiative and proficiency bonus are also computed, not stored.

Actions are not stored either: they are built on every request, as explained in [How actions are built](#how-actions-are-built). On leveling up, the species' and lineage's `AdditionalSpells` for that level are added to `Spells`.

### CampaignStats

One document per character and campaign, with the same key as `CampaignCharacters`. It starts as a copy of BaseStats and changes on leveling up.

| Field          | Type       | Stores                                                                            | Example                                                    |
| -------------- | ---------- | --------------------------------------------------------------------------------- | ---------------------------------------------------------- |
| `CampaignID`   | `string`   | PK, → Campaigns                                                                   | `"camp_002"`                                               |
| `CharacterID`  | `string`   | PK, → Characters                                                                  | `"pj_001"`                                                 |
| `Strength`     | `int`      | Current Strength                                                                  | `17`                                                       |
| `Dexterity`    | `int`      | Current Dexterity                                                                 | `13`                                                       |
| `Constitution` | `int`      | Current Constitution                                                              | `15`                                                       |
| `Intelligence` | `int`      | Current Intelligence                                                              | `8`                                                        |
| `Wisdom`       | `int`      | Current Wisdom                                                                    | `12`                                                       |
| `Charisma`     | `int`      | Current Charisma                                                                  | `10`                                                       |
| `Speed`        | `int`      | Speed in feet                                                                     | `30`                                                       |
| `MaxHealth`    | `int`      | Current max HP                                                                    | `31`                                                       |
| `Skills`       | `string[]` | Proficient skills                                                                 | `["athletics", "intimidation", "perception", "survival"]` |
| `SavingThrows` | `string[]` | Proficient saving throws                                                          | `["strength", "constitution"]`                             |
| `ArmorProf`    | `string[]` | Armor categories the character can use                                            | `["light", "medium", "heavy", "shield"]`                   |
| `WeaponProf`   | `string[]` | Weapon categories the character can use, plus specific weapons from the species   | `["simple", "martial"]`                                    |
| `ToolProf`     | `string[]` | Tools the character can use; empty if none                                        | `[]`                                                       |

### Inventory

One document per character and campaign, with the same key as `CampaignCharacters`. It starts with the copy of BaseGear. It is edited by the player, only for their own character, and by the DM, for any character in their campaign.

| Field         | Type       | Stores                                          | Example      |
| ------------- | ---------- | ----------------------------------------------- | ------------ |
| `CampaignID`  | `string`   | PK, → Campaigns                                 | `"camp_002"` |
| `CharacterID` | `string`   | PK, → Characters                                | `"pj_001"`   |
| `Gold`        | `int`      | Current gold                                    | `74`         |
| `Silver`      | `int`      | Current silver; 10 equal 1 gold                 | `5`          |
| `Bronze`      | `int`      | Current bronze; 10 equal 1 silver               | `8`          |
| `Items`       | `object[]` | Everything carried: weapons, armor and items    | See below    |

Each element of `Items` has these fields:

| Field         | Type      | Stores                                                   | Example                                 |
| ------------- | --------- | -------------------------------------------------------- | --------------------------------------- |
| `Origin`      | `string`  | Whether it is official or homebrew                       | `"campaign"`                            |
| `Table`       | `string`  | Which catalog table to look it up in                     | `"weapons"`                             |
| `ID`          | `string`  | → Weapons, Armors, Items or CustomContent                | `"hb_7f3a"`                             |
| `Quantity`    | `int`     | Quantity                                                 | `1`                                     |
| `Equipped`    | `bool`    | Whether it is worn or in hand                            | `true`                                  |
| `Description` | `string?` | Description of this particular item; `null` if it has none | `"Tiene grabado el escudo de su clan"` |

### How actions are built

A character's actions are not stored: the backend builds them on every request, with a single function, from what the character has in this campaign. If the character changes weapons, levels up or gains a feat, its actions change on their own.

1. **Gather the actions** from five places: weapons with `Equipped` in `Inventory`, cantrips and prepared spells in `Spells`, features in `Features` that have an `Action`, all StandardActions and the `AdditionalActions`.
2. **For weapons**, add the proficiency bonus to the attack if the weapon's category or ID is in `WeaponProf`. Add the Strength modifier to the attack and the main damage: for ranged weapons, Dexterity, and with `finesse`, the higher of the two. Also add the weapon's `AttackBonus`.
3. **For spells**, the attack is the proficiency bonus plus the class's `SpellAbility` modifier, and the saving throw DC is 8 plus both. Damage adds that modifier only if `AddsModifier` is `true`.
4. **Apply the `Modifiers`** from feats, features and equipped items, only to the actions that match their `Applies`.
5. **Return everything in the `Action` format**, the same one monsters use, with attack and damage already added up.

Feature actions and `AdditionalActions` are used as-is, plus any `Modifiers` that apply. Their uses still come from `FeatureUses`.

A level 5 ranger with Dexterity 16, the Archery feat and a +1 longbow equipped attacks at +9: +3 Dexterity, +3 proficiency, +2 Archery and +1 from the bow. The damage is 1d8+4. If the bow is put away, the action disappears; at level 9, the attack goes up to +10.

## Homebrew content

### CustomContent

Stores the weapons, armor, items, spells, classes, backgrounds, species and feats the DM creates. Monsters go separately, in `CampaignMonsters`.

| Field        | Type      | Stores                                                                         | Example                                                            |
| ------------ | --------- | ------------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `ID`         | `string`  | PK; prefixed with `hb_` so it doesn't clash with official IDs                  | `"hb_7f3a"`                                                        |
| `CampaignID` | `string`  | → Campaigns; only visible in that campaign                                     | `"camp_002"`                                                       |
| `Table`      | `string`  | What kind it is: uses the catalog table name                                   | `"weapons"`                                                        |
| `BasedOn`    | `string?` | Official ID it copied; `null` if created from scratch                          | `"longsword"`                                                      |
| `Name`       | `string`  | Display name                                                                   | `"Filo del Alba"`                                                  |
| `Data`       | `object`  | The rest of that table's fields in the Compendium, without repeating ID or name | `{ "Damage": [{ "DiceDmg": "1d8+1", "DmgType": ["radiant"] }], "AttackBonus": 1 }` |

Since `Data` uses the same fields as the Compendium, the code that shows or uses an official weapon also works for a homebrew one.

**Using it in another campaign:** the DM can copy their homebrew content to another campaign they also run. A new record is created, with a different `ID` and the target `CampaignID`. The two copies are independent: editing one doesn't change the other. If the copied content uses other homebrew content, like a class with its own spells, that is copied too. Monsters in `CampaignMonsters` work the same way.

## Monsters and combat

### MonsterTemplates

The default set, the same for every campaign. DMs don't modify it.

| Field                 | Type       | Stores                                                                                   | Example                                                  |
| --------------------- | ---------- | ---------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| `ID`                  | `string`   | PK. The monster's internal, unique code: other tables use it to point to it. Never shown or changed | `"zombie"`                                  |
| `Name`                | `string`   | Name shown on screen. Can be translated or corrected without breaking anything           | `"Zombi"`                                                |
| `Description`         | `string`   | Descriptive text                                                                         | `"Un cadáver reanimado…"`                                |
| `Type`                | `string`   | Creature type                                                                            | `"undead"`                                               |
| `Tags`                | `string[]` | Subgroups, like `goblinoid` or `demon`; empty if none                                    | `[]`                                                     |
| `Size`                | `string`   | Size                                                                                     | `"medium"`                                               |
| `Challenge`           | `decimal`  | Challenge rating; `0.25` is shown as 1/4                                                 | `0.25`                                                   |
| `AC`                  | `int`      | Armor class                                                                              | `8`                                                      |
| `Health`              | `int`      | Average HP                                                                               | `15`                                                     |
| `HitDice`             | `string`   | Hit dice plus the Constitution bonus; rolled to get HP                                   | `"2d8+6"`                                                |
| `Speed`               | `object`   | Speed in feet, per movement type                                                         | `{ "Walk": 20 }`                                         |
| `Stats`               | `object`   | The 6 abilities                                                                          | `{ "Strength": 13, "Dexterity": 6, … }`                  |
| `SavingThrows`        | `object`   | Total bonus, only where proficient                                                       | `{ "wisdom": 0 }`                                        |
| `Skills`              | `object`   | Total bonus, only where proficient                                                       | `{}`                                                     |
| `Vulnerabilities`     | `string[]` | Damage types taken double                                                                | `[]`                                                     |
| `Resistances`         | `string[]` | Damage types taken at half                                                               | `[]`                                                     |
| `DamageImmunities`    | `string[]` | Damage types that don't affect it                                                        | `["poison"]`                                             |
| `ConditionImmunities` | `string[]` | Conditions that don't affect it                                                          | `["poisoned"]`                                           |
| `Senses`              | `object`   | Senses, in feet                                                                          | `{ "Darkvision": 60 }`                                   |
| `Languages`           | `string[]` | Languages                                                                                | `[]`                                                     |
| `Traits`              | `object[]` | Passive traits                                                                           | `[{ "Name": "Aguante no muerto", "Description": "…" }]` |
| `Actions`             | `object[]` | Actions, reactions and legendary actions                                                 | See below                                                |
| `Spells`              | `object[]` | → Spells.SpellName, with uses per day: `{ "Origin": "compendium", "ID": "sleep", "PerDay": 1 }`; `null` if at will | `[]`                          |
| `SpellAbility`        | `string?`  | Spellcasting ability, like `"intelligence"`; `null` if it doesn't cast                   | `null`                                                   |
| `LegendaryActions`    | `int`      | How many legendary actions it can use per round; 0 if none. Each one's details go in Actions | `0`                                                  |
| `LegendaryResistances` | `int`     | How many times per day it can turn a failed saving throw into a success; 0 if none      | `0`                                                      |

Three values are computed, not stored. XP comes from `Challenge` using the official table (10 at challenge 0, or 0 if it has no attacks). Passive perception is 10 plus the `perception` bonus, or plus the Wisdom modifier if not proficient. The saving throw DC for its spells is 8 plus the proficiency bonus, which comes from `Challenge`, plus the `SpellAbility` modifier.

Each element of `Actions` uses the Compendium's `Action` format, the same one every action in the game uses. For monsters, `AttackBonus` and `Damage` already include everything:

| Field          | Type       | Stores                                                                                          | Example                                           |
| -------------- | ---------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| `Name`         | `string`   | Action name                                                                                     | `"Golpe"`                                         |
| `Kind`         | `string`   | Action, bonus action, reaction or legendary                                                     | `"action"`                                        |
| `AttackBonus`  | `int?`     | Attack bonus; `null` if it doesn't roll to attack                                               | `3`                                               |
| `Range`        | `object?`  | Reach in feet                                                                                   | `{ "Normal": 5, "Max": null }`                    |
| `AreaOfEffect` | `object?`  | Shape and size in feet                                                                          | `null`                                            |
| `SavingThrow`  | `object?`  | Ability and DC, like `{ "Ability": "dexterity", "DC": 15 }`; `null` if no saving throw is required | `null`                                         |
| `Damage`       | `object[]` | One per damage type                                                                             | `[{ "DiceDmg": "1d8+1", "DmgType": ["bludgeoning"] }]` |
| `Recharge`     | `string?`  | Which d6 result recharges it, like `"5-6"`; `null` if it isn't spent                            | `null`                                            |
| `Description`  | `string`   | Effect text                                                                                     | `"…"`                                             |

### CampaignMonsters

The ones the DM modified or created. It has every field of MonsterTemplates, plus these:

| Field              | Type      | Stores                                                          | Example      |
| ------------------ | --------- | --------------------------------------------------------------- | ------------ |
| `ID`               | `string`  | PK                                                              | `"cm_01"`    |
| `CampaignID`       | `string`  | → Campaigns                                                     | `"camp_002"` |
| `BasedOn`          | `string?` | → MonsterTemplates; `null` if created from scratch              | `"zombie"`   |
| `ReplacesTemplate` | `bool`    | `true` if it replaces the original in the list; `false` if it is a variant | `true` |

When editing a monster from the set, the DM chooses whether only theirs stays in the list or both do. `ReplacesTemplate` stores that choice.

The list the DM sees is the templates plus their campaign's monsters, minus the replaced templates. To restore the original, the copy is deleted.

### Encounters

| Field         | Type       | Stores                                                         | Example                                                        |
| ------------- | ---------- | -------------------------------------------------------------- | -------------------------------------------------------------- |
| `ID`          | `string`   | PK                                                             | `"enc_01"`                                                     |
| `CampaignID`  | `string`   | → Campaigns                                                    | `"camp_002"`                                                   |
| `Name`        | `string`   | Combat name                                                    | `"Emboscada en la cripta"`                                     |
| `Status`      | `string`   | Combat status; while `preparing`, only the DM sees it          | `"active"`                                                     |
| `Round`       | `int`      | Current round                                                  | `2`                                                            |
| `CurrentTurn` | `int`      | Position in `TurnOrder` of whoever is playing, from 0          | `0`                                                            |
| `TurnOrder`   | `object[]` | → Characters or EncounterMonsters, sorted by initiative        | `[{ "Kind": "character", "ID": "pj_001", "Initiative": 17 }]` |

### EncounterMonsters

One row per monster in combat: three zombies are three rows, each with its own HP.

| Field                       | Type       | Stores                                                                  | Example                          |
| --------------------------- | ---------- | ----------------------------------------------------------------------- | -------------------------------- |
| `ID`                        | `string`   | PK                                                                      | `"enc_01_a"`                     |
| `EncounterID`               | `string`   | → Encounters                                                            | `"enc_01"`                       |
| `Origin`                    | `string`   | Whether it comes from the default set or from the campaign              | `"template"`                     |
| `MonsterID`                 | `string`   | → MonsterTemplates or CampaignMonsters                                  | `"zombie"`                       |
| `Nickname`                  | `string`   | To tell them apart at the table                                         | `"Zombi 1"`                      |
| `Snapshot`                  | `object`   | Copy of the sheet when entering combat                                  | `{ "AC": 8, "Actions": […] }`    |
| `MaxHealth`                 | `int`      | This monster's max HP                                                   | `15`                             |
| `CurrentHealth`             | `int`      | Remaining HP                                                            | `6`                              |
| `TempHealth`                | `int`      | Temporary HP                                                            | `0`                              |
| `Conditions`                | `string[]` | Active conditions                                                       | `["prone"]`                      |
| `LegendaryActionsUsed`      | `int`      | Legendary actions already used this round                               | `0`                              |
| `LegendaryResistancesLeft`  | `int`      | Remaining legendary resistances; starts at its sheet's maximum          | `0`                              |
| `SpellUses`                 | `object`   | Times each per-day spell has been used, like `{ "sleep": 1 }`           | `{}`                             |
| `SpentActions`              | `string[]` | → Actions.Name; actions with `Recharge` that were spent and not yet recharged | `[]`                       |
| `ConcentratingOn`           | `string?`  | Spell being concentrated on; `null` if none                             | `null`                           |

## Story

The DM builds the story with chapters, and each chapter has events. An event connects everything else: where it happens, who appears, which combats it has and which rewards it gives.

The four tables share two fields to avoid spoiling surprises. `Revealed` says whether players can already see it, and `DMNotes` is only for the DM. The server must not send players the notes, anything not revealed, or combats in `preparing`.

Even when something is revealed, some data is only for the DM. A location's `Items` and an event's rewards (`Rewards`, `RewardGold` and `RewardXP`) are only shown once handed out. The HP and sheet of monsters in combat are never shown.

### Chapters

| Field         | Type      | Stores                                     | Example                          |
| ------------- | --------- | ------------------------------------------ | -------------------------------- |
| `ID`          | `string`  | PK                                         | `"chap_01"`                      |
| `CampaignID`  | `string`  | → Campaigns                                | `"camp_002"`                     |
| `Order`       | `int`     | Position in the story                      | `1`                              |
| `Title`       | `string`  | Chapter title                              | `"La cripta olvidada"`           |
| `Description` | `string`  | Summary for the players                    | `"Algo despierta bajo el pueblo…"` |
| `Status`      | `string`  | Whether it is pending, in progress or finished | `"active"`                   |
| `Revealed`    | `bool`    | Whether players can see it                 | `true`                           |
| `DMNotes`     | `string?` | DM's private notes                         | `"El alcalde es el culpable"`    |

### Events

| Field         | Type       | Stores                                                                             | Example                                                                           |
| ------------- | ---------- | ---------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| `ID`          | `string`   | PK                                                                                 | `"ev_01"`                                                                         |
| `CampaignID`  | `string`   | → Campaigns                                                                        | `"camp_002"`                                                                      |
| `ChapterID`   | `string?`  | → Chapters; `null` if it is a standalone event                                     | `"chap_01"`                                                                       |
| `Order`       | `int`      | Position within the chapter                                                        | `2`                                                                               |
| `Title`       | `string`   | Event title                                                                        | `"Emboscada en la cripta"`                                                        |
| `Description` | `string`   | What happens                                                                       | `"Los muertos se levantan…"`                                                      |
| `Status`      | `string`   | Whether it is pending, in progress, finished or skipped                            | `"pending"`                                                                       |
| `LocationID`  | `string?`  | → Locations; where it happens                                                      | `"loc_02"`                                                                        |
| `NPCs`        | `string[]` | → NPCs; who appears                                                                | `["npc_01"]`                                                                      |
| `Encounters`  | `string[]` | → Encounters; the event's combats                                                  | `["enc_01"]`                                                                      |
| `Rewards`     | `object[]` | Items obtained                                                                     | `[{ "Origin": "compendium", "Table": "items", "ID": "potion-of-healing", "Quantity": 2 }]` |
| `RewardGold`  | `int`      | Total gold, to split among the characters; 0 if none                               | `50`                                                                              |
| `RewardXP`    | `int`      | Total XP, to split among the characters, on top of the monsters' XP; 0 if none     | `100`                                                                             |
| `Revealed`    | `bool`     | Whether players can see it                                                         | `false`                                                                           |
| `DMNotes`     | `string?`  | DM's private notes                                                                 | `"Si huyen, los persiguen"`                                                       |

### NPCs

| Field         | Type      | Stores                                                   | Example                                     |
| ------------- | --------- | -------------------------------------------------------- | ------------------------------------------- |
| `ID`          | `string`  | PK                                                       | `"npc_01"`                                  |
| `CampaignID`  | `string`  | → Campaigns                                              | `"camp_002"`                                |
| `Name`        | `string`  | Character name                                           | `"Alcalde Orsik"`                           |
| `Description` | `string`  | Appearance, personality and role in the story            | `"Amable, pero suda mucho"`                 |
| `Attitude`    | `string`  | How it treats the party                                  | `"friendly"`                                |
| `Status`      | `string`  | Whether it is alive, dead or missing                     | `"alive"`                                   |
| `LocationID`  | `string?` | → Locations; where it usually is                         | `"loc_01"`                                  |
| `Sheet`       | `object?` | Monster sheet it uses if it fights; `null` if it doesn't | `{ "Origin": "template", "ID": "noble" }`   |
| `Revealed`    | `bool`    | Whether players already know it                          | `true`                                      |
| `DMNotes`     | `string?` | DM's private notes                                       | `"Trabaja para el nigromante"`              |

`Sheet` avoids repeating AC, HP and attacks: it points to MonsterTemplates or CampaignMonsters, just like monsters in combat.

### Locations

| Field         | Type       | Stores                                                       | Example                                   |
| ------------- | ---------- | ------------------------------------------------------------ | ----------------------------------------- |
| `ID`          | `string`   | PK                                                           | `"loc_02"`                                |
| `CampaignID`  | `string`   | → Campaigns                                                  | `"camp_002"`                              |
| `ParentID`    | `string?`  | → Locations; the location that contains it                   | `"loc_01"`                                |
| `Name`        | `string`   | Location name                                                | `"Cripta de San Aldor"`                   |
| `Type`        | `string`   | Kind of location                                             | `"dungeon"`                               |
| `Description` | `string`   | What players see on arrival                                  | `"Una escalera baja hacia la oscuridad"`  |
| `Items`       | `object[]` | Items at the location, in the same format as `Rewards`       | `[]`                                      |
| `Revealed`    | `bool`     | Whether players have already discovered it                   | `false`                                   |
| `DMNotes`     | `string?`  | DM's private notes                                           | `"Hay una puerta secreta al norte"`       |

### Story items

They don't need their own table. Official ones come from the Compendium, and the ones the DM invents, like a key or a letter, go in `CustomContent`. When a player picks one up, it is added to their `Inventory` and removed from `Rewards` or from the location. The event's gold and XP are handed out only once: they are split among the characters, and `RewardGold` and `RewardXP` are set to 0.

## Allowed values

Types are the same as in Compendium & Rules, plus `datetime`: date and time in ISO 8601 format. Abilities, skills, damage types and feature sources also use the lists from that document.

| List              | Used in                                                         | Values                                                                                                                                                                                  |
| ----------------- | --------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Content origin    | `Origin` in characters, inventory, monster spells and story items | `compendium`, `campaign`                                                                                                                                                              |
| Monster origin    | `EncounterMonsters.Origin`, `NPCs.Sheet.Origin`                 | `template`, `campaign`                                                                                                                                                                  |
| Catalog tables    | `Table`                                                         | `weapons`, `armors`, `items`; only in CustomContent: `spells`, `classes`, `backgrounds`, `species`, `feats`                                                                             |
| Campaign status   | `Campaigns.Status`                                              | `active`, `paused`, `finished`                                                                                                                                                          |
| Character status  | `CampaignCharacters.Status`                                     | `active`, `dead`, `left`                                                                                                                                                                |
| Combat status     | `Encounters.Status`                                             | `preparing`, `active`, `finished`                                                                                                                                                       |
| Action kind       | `Kind` of every action                                          | `action`, `bonus-action`, `reaction`; only for monsters: `legendary`                                                                                                                    |
| Participant       | `TurnOrder.Kind`                                                | `character`, `monster`                                                                                                                                                                  |
| Conditions        | `Conditions`, `ConditionImmunities`                             | `blinded`, `charmed`, `deafened`, `frightened`, `grappled`, `incapacitated`, `invisible`, `paralyzed`, `petrified`, `poisoned`, `prone`, `restrained`, `stunned`, `unconscious`; only in `ConditionImmunities`: `exhaustion` |
| Creature type     | `Type`                                                          | `aberration`, `beast`, `celestial`, `construct`, `dragon`, `elemental`, `fey`, `fiend`, `giant`, `humanoid`, `monstrosity`, `ooze`, `plant`, `undead`                                   |
| Size              | `Size`                                                          | `tiny`, `small`, `medium`, `large`, `huge`, `gargantuan`                                                                                                                                |
| Story status      | `Chapters.Status`, `Events.Status`                              | `pending`, `active`, `finished`; only in events: `skipped`                                                                                                                              |
| NPC attitude      | `NPCs.Attitude`                                                 | `friendly`, `indifferent`, `hostile`                                                                                                                                                    |
| NPC status        | `NPCs.Status`                                                   | `alive`, `dead`, `missing`                                                                                                                                                              |
| Location type     | `Locations.Type`                                                | `region`, `settlement`, `building`, `dungeon`, `wilderness`                                                                                                                             |
