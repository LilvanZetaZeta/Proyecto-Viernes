package com.example.demo;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;
import java.util.List;

@RestController
@RequestMapping("/")
public class PersonaController {

    @Autowired 
    private PersonaRepository repo;

    @PostMapping("/guardar")
    public String guardar(@RequestBody Persona p) {
        repo.save(p);
        return "Spring Caos: Guardado con éxito";
    }

    @GetMapping("/listar")
    public List<Persona> listar() {
        return repo.findAll();
    }
}