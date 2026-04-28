package com.ecommerce.servico_pedidos.Model;

import java.time.LocalDateTime;
import java.util.List;

import jakarta.persistence.CascadeType;
import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.OneToMany;
import jakarta.persistence.PrePersist;
import jakarta.persistence.PreUpdate;
import jakarta.persistence.Table;
import lombok.Data;

@Data
@Entity
@Table(name= "pedidos")
public class Pedido {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    private Long id;

    @Column(name = "clienteid")
    private Long clienteId;
    private String status;
    private Double total;
    private String enderecoEntrega;
    private LocalDateTime criadoEm;
    private LocalDateTime atualizadoEm;

    @OneToMany(mappedBy = "pedido",cascade = CascadeType.ALL)
    private List<ItemPedido> itens;

    @PrePersist
    public void PrePersist(){ 
        criadoEm = LocalDateTime.now();
        atualizadoEm = LocalDateTime.now();
        status = "PENDENTE";
    }

    @PreUpdate
    public void PreUpdate(){
        atualizadoEm = LocalDateTime.now();
    }




    
}
