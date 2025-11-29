package handlers

import (
    "sync"
    "github.com/gofiber/fiber/v2"
)

func GetDashboard(c *fiber.Ctx) error {
    results := make(map[string]interface{})
    var wg sync.WaitGroup
    var mu sync.Mutex

    widgets := map[string]map[string]interface{}{
        "dailySales": {
            "auth": `map[roles:[admin manager analyst]]`,
            "query": `SELECT DATE(created_at) AS day, SUM(total) AS total
FROM orders
WHERE status = 'completed' AND created_at >= NOW() - INTERVAL '30 days'
GROUP BY day
ORDER BY day
`,
            "source": `sql`,
            "type": `timeseries`,
        },
        "lowStock": {
            "auth": `map[roles:[admin manager]]`,
            "query": `SELECT name, stock, branch_id
FROM items
WHERE stock < 5
`,
            "source": `sql`,
            "type": `table`,
        },
        "totalSales": {
            "auth": `map[roles:[admin manager analyst]]`,
            "format": `number`,
            "query": `SELECT SUM(total) FROM orders
WHERE status = 'completed' AND created_at >= NOW() - INTERVAL '30 days'
`,
            "source": `sql`,
            "type": `metric`,
        },
    }

    for name, widget := range widgets {
        wg.Add(1)
        go func(n string, w map[string]interface{}) {
            defer wg.Done()
            var data []map[string]interface{}
            if source, ok := w["source"].(string); ok && source == "sql" {
                if query, ok := w["query"].(string); ok {
                    DB.Raw(query).Scan(&data)
                }
            }
            // For simplicity, assume all return []map
            mu.Lock()
            results[n] = data
            mu.Unlock()
        }(name, widget)
    }

    wg.Wait()
    return c.JSON(results)
}
