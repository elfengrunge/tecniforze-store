#!/usr/bin/env bash
# Demostración de los servicios web de Tecniforze Store.
# Uso: en una terminal "go run . -web" y en otra "bash docs/demo.sh".
# Cada paso hace una pausa para explicarlo en el video (Enter para seguir).
API=${API:-http://localhost:8080/api}
paso() { echo; echo "==== $1"; echo "\$ $2"; read -r -p "(Enter)"; eval "$2"; echo; }

paso "1. Salud del servicio"                 "curl -s $API/salud"
paso "2. Catálogo filtrado por categoría"     "curl -s '$API/productos?categoria=suministros'"
paso "3. Un producto con su stock"           "curl -s $API/productos/RE-005"
paso "4. Crear producto (201)"               "curl -s -X POST $API/productos -d '{\"sku\":\"SU-030\",\"nombre\":\"Toner Ricoh IM 430 negro\",\"categoria\":\"suministros\",\"precio\":89.90,\"stock\":10}'"
paso "5. Validación: precio negativo (400)"  "curl -s -X POST $API/productos -d '{\"sku\":\"SU-031\",\"nombre\":\"X\",\"categoria\":\"suministros\",\"precio\":-5}'"
paso "6. Cambiar precio (setter que valida)" "curl -s -X PUT $API/productos/SU-030/precio -d '{\"precio\":84.50}'"
paso "7. Entrada de mercadería"              "curl -s -X POST $API/inventario/RE-005/entradas -d '{\"cantidad\":3}'"
paso "8. Registrar cliente (valida cédula y correo)" "curl -s -X POST $API/clientes -d '{\"identificacion\":\"0923456789\",\"nombre\":\"Juan Torres\",\"correo\":\"juan@example.com\"}'"
paso "9. Listar clientes"                    "curl -s $API/clientes"
paso "10. Compra con TARJETA (polimorfismo MetodoPago)" "curl -s -X POST $API/pedidos -d '{\"cliente\":\"0923456789\",\"items\":[{\"sku\":\"SU-030\",\"cantidad\":2},{\"sku\":\"RE-005\",\"cantidad\":1}],\"pago\":{\"tipo\":\"tarjeta\",\"titular\":\"Juan Torres\",\"numero\":\"4111 1111 1111 1111\",\"cupo\":1000}}'"
paso "11. Compra sin stock (409)"            "curl -s -X POST $API/pedidos -d '{\"cliente\":\"0923456789\",\"items\":[{\"sku\":\"EQ-002\",\"cantidad\":50}],\"pago\":{\"tipo\":\"efectivo\",\"entregado\":999999}}'"
paso "12. Pedidos pagados"                   "curl -s '$API/pedidos?estado=pagado'"
paso "13. Enviar el pedido 1003"             "curl -s -X PUT $API/pedidos/1003/estado -d '{\"estado\":\"enviado\"}'"
paso "14. Transición inválida (409)"         "curl -s -X PUT $API/pedidos/1003/estado -d '{\"estado\":\"pagado\"}'"
paso "15. Cancelar pedido 1002 (devuelve stock y anula factura)" "curl -s -X DELETE $API/pedidos/1002"
paso "16. Facturas"                          "curl -s $API/facturas"
paso "17. Resumen del mes"                   "curl -s $API/reportes/resumen"
paso "18. Concurrencia: 30 compras a la vez del mismo repuesto" "for i in \$(seq 30); do curl -s -o /dev/null -w '%{http_code} ' -X POST $API/pedidos -d '{\"cliente\":\"0912345678\",\"items\":[{\"sku\":\"RE-005\",\"cantidad\":1}],\"pago\":{\"tipo\":\"efectivo\",\"entregado\":1000}}' & done; wait; echo; curl -s $API/productos/RE-005"
