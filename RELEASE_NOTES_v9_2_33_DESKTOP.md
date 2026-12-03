# Selector Cine 365 · Escritorio 9.2.33

Al cambiar de búsqueda o salir de Descubrir, la interfaz cancela la petición anterior. La consulta periódica del progreso de precarga espera a que termine la anterior, incluso si el motor responde despacio.

El estado de una ficha que se oculta o se muestra mientras hay una comprobación de conexión en curso se comunica al terminar esa comprobación. Esto evita que el diagnóstico siga esperando señales de una ficha que ya se ha ocultado.
