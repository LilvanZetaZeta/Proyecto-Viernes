package com.example.demo;
import jakarta.persistence.*;

@Entity @Table(name = "personas")
public class Persona {
    @Id @GeneratedValue(strategy = GenerationType.IDENTITY) public Long id;
    public String nombre; public String dni;
}