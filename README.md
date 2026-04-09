# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:
- input validation
- better error handling
- improved API responses
- code refactoring

## Submission

Submit a GitHub repository containing:
- your updated code
- a README explaining:
  - what issues you found
  - how you fixed them
  - what improvement you added


Bug di handlers
- GetTask 
  - tidak ada input error
  - menggunakan status code yang tidak sesuai (200 untuk error)
  + saya menambahkan validasi input dan menggunakan status code yang tepat (400, 404)

- CreateTask
  - user dapat mengirim field ID yang seharusnya dikelola server
  - tidak ada validasi input sehingga data kosong bisa masuk
  - tidak ada mekanisme untuk mencegah duplicate ID
  - tidak menggunakan HTTP status code yang sesuai
  + saya menambahkan validasi input, membatasi field input, dan mengatur ID di backend

- DeleteTask
  - tidak ada validasi input
  - tidak ada pengecekan apakah data ada atau tidak
  + saya menambahkan validasi input dan pengecekan data sebelum dihapus

Bug di store
- GetTaskByID
  - menggunakan pointer ke variable loop (range) sehingga menghasilkan data yang tidak valid
  + diperbaiki dengan mengakses slice langsung menggunakan index

- AddTask
  - ID tidak diatur oleh sistem
  - memungkinkan duplicate ID
  - user dapat mengontrol ID
  + saya tambahkan mekanisme penentuan ID otomatis

- DeleteTask
  - tidak ada feedback berhasil atau tidak
  - loop tidak berhenti setelah data ditemukan (inefficient)
  + saya tambahkan feedback berhasil atau tidak
  + saya tambahkan loop berhenti setelah data ditemukan (inefficient)