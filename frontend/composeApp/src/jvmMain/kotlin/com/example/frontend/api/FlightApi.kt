package com.example.frontend.api

import com.example.frontend.model.Flight
import com.example.frontend.model.PurchaseRequest
import io.ktor.client.*
import io.ktor.client.call.*
import io.ktor.client.engine.cio.*
import io.ktor.client.plugins.contentnegotiation.*
import io.ktor.client.request.*
import io.ktor.http.*
import io.ktor.serialization.kotlinx.json.*
import kotlinx.serialization.json.Json

class FlightApi(private val baseUrl: String = "http://localhost:8080") {

    private val client = HttpClient(CIO) {
        install(ContentNegotiation) {
            json(Json { ignoreUnknownKeys = true })
        }
        expectSuccess = true
    }

    suspend fun getFlights(): List<Flight> =
        client.get("$baseUrl/api/flights").body()

    suspend fun searchFlights(destination: String, date: String): List<Flight> =
        client.get("$baseUrl/api/flights/search") {
            parameter("destination", destination)
            parameter("date", date)
        }.body()

    suspend fun purchaseTicket(request: PurchaseRequest) {
        client.post("$baseUrl/api/purchases") {
            contentType(ContentType.Application.Json)
            setBody(request)
        }
    }
}
