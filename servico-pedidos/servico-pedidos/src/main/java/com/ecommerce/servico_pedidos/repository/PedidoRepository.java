package com.ecommerce.servico_pedidos.repository;

import com.ecommerce.servico_pedidos.Model.Pedido;
import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.stereotype.Repository;

@Repository
public interface PedidoRepository extends JpaRepository<Pedido, Long> {
}