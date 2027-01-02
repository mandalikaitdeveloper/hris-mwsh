# L012 — A test without the real middlewares proved a fix that did not work

Date: 2027-01-02 · Area: code · Source: review · Status: active
Keywords: middleware, multipart, upload, temporary file, huma.WithContext, request copy, httpserver, app.New, test

## Symptom

A test showed that the server removes the temporary files of an upload. The real API kept each file on its disk.

## Cause

The test called the layer with a small handler of its own. In the real app, the sign-in middleware copies the request.
The handler parsed the form on the copy, and the layer looked at the original.

## Rule

Prove a layer around the request through the real app, with a signed-in call.

## Guard

A line in the `backend-testing` skill, and a test that uploads through the real app and counts the files.

## Evidence

Security gate of the import API on 2027-01-02, finding F1: 14 uploads left 14 files.
