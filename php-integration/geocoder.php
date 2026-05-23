<?php

/**
 * Self-Hosted Geocoding Integration
 * Drop-in replacement for gc/nominatim.php
 *
 * Usage:
 *   $geocoder = new Geocoder('your-api-key');
 *   $address = $geocoder->reverse(-13.9626, 33.7741);
 *   $results = $geocoder->search('Lilongwe');
 */

class Geocoder {
    private $apiUrl;
    private $apiKey;
    private $fallbackUrl;

    public function __construct($apiKey = null) {
        $this->apiUrl = getenv('GEOCODING_API_URL') ?: 'http://localhost:9000';
        $this->apiKey = $apiKey ?: getenv('GEOCODING_API_KEY') ?: 'your-api-key-here';
        $this->fallbackUrl = 'https://nominatim.openstreetmap.org';
    }

    public function reverse($lat, $lng) {
        $result = $this->callLocal('reverse', ['lat' => $lat, 'lon' => $lng]);
        if ($result !== false) {
            return $result;
        }
        return $this->callFallbackReverse($lat, $lng);
    }

    public function search($query) {
        $result = $this->callLocal('search', ['q' => $query]);
        if ($result !== false) {
            return $result;
        }
        return $this->callFallbackSearch($query);
    }

    private function callLocal($endpoint, $params) {
        $params['key'] = $this->apiKey;
        $url = $this->apiUrl . '/' . $endpoint . '?' . http_build_query($params);

        $response = $this->httpGet($url);
        if ($response === false) {
            return false;
        }

        $data = json_decode($response, true);
        if (isset($data['error'])) {
            return false;
        }

        return $data;
    }

    private function callFallbackReverse($lat, $lng) {
        $url = $this->fallbackUrl . '/reverse?' . http_build_query([
            'format' => 'json', 'lat' => $lat, 'lon' => $lng,
            'zoom' => 18, 'addressdetails' => 1
        ]);
        $response = $this->httpGet($url);
        if ($response === false) return null;

        $data = json_decode($response, true);
        return $data['display_name'] ?? null;
    }

    private function callFallbackSearch($query) {
        $url = $this->fallbackUrl . '/search?' . http_build_query([
            'format' => 'json', 'q' => $query,
            'polygon' => 0, 'addressdetails' => 1
        ]);
        $response = $this->httpGet($url);
        if ($response === false) return [];

        $data = json_decode($response, true);
        if (!is_array($data)) return [];

        $results = [];
        foreach ($data as $item) {
            $results[] = [
                'address' => $item['display_name'] ?? '',
                'lat' => $item['lat'] ?? '',
                'lon' => $item['lon'] ?? ''
            ];
        }
        return $results;
    }

    private function httpGet($url) {
        $ctx = stream_context_create([
            'http' => ['timeout' => 10, 'user_agent' => 'GeocodingClient/1.0']
        ]);
        return @file_get_contents($url, false, $ctx);
    }
}

// Web endpoint - compatible with existing gc/nominatim.php pattern
if (isset($_GET['cmd'])) {
    $geocoder = new Geocoder();

    if ($_GET['cmd'] == 'latlng' && isset($_GET['lat'], $_GET['lng'])) {
        $result = $geocoder->reverse($_GET['lat'], $_GET['lng']);
        echo json_encode($result);
        die;
    }

    if ($_GET['cmd'] == 'address' && isset($_GET['search'])) {
        $result = $geocoder->search($_GET['search']);
        echo json_encode($result);
        die;
    }
}

// CLI testing
if (php_sapi_name() === 'cli' && isset($argv[1])) {
    $geocoder = new Geocoder();
    if ($argv[1] === 'reverse' && isset($argv[2], $argv[3])) {
        echo $geocoder->reverse($argv[2], $argv[3]) . "\n";
    } elseif ($argv[1] === 'search' && isset($argv[2])) {
        $results = $geocoder->search($argv[2]);
        foreach (array_slice($results, 0, 5) as $r) {
            echo "- {$r['address']} ({$r['lat']}, {$r['lon']})\n";
        }
    } else {
        echo "Usage: php geocoder.php reverse <lat> <lon>\n";
        echo "       php geocoder.php search '<query>'\n";
    }
}
?>
