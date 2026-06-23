func crawl (url, depth):
    
    if depth == 0 -> return

    if already visited -> return

    mark as visited

    aquire semaphore  slot

    fetch page + extract links

    release semaphore slot

    record result

    for each link found: 
        wg.Add(1)
        go func():
            defer wg.Done()
            crawl(link, depth - 1)