# L007 — The new table had the features of the wanted one, but not its behavior

Date: 2027-01-02 · Area: process · Source: user · Status: active
Keywords: table, pin, drag, scroll, model, example, design, parity, screen

## Symptom

The owner named a screen as the model for the table. Two times the owner said that the pins and the scroll did not match.

## Cause

The design listed the features, for example pin, order, and scroll. It did not list how each one acts: the place of its control, the drag, and the wheel.

## Rule

Before you call a model screen done, check each behavior of it in the browser: place, pointer, wheel, keyboard.

## Guard

The checklist of `frontend-design` has this row.

## Evidence

The first version held the pins in the panel "Kolom". A second read found five more gaps. Examples: no room made during a drag, and no pull with the mouse.
