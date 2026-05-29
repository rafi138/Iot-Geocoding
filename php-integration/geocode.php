<?
		$gsValues = array();
		include ('../../config.custom.php');

		// Self-hosted API gateway config
		$geo_api_url = 'http://geocode.gpsloc.net:9000';
		$geo_api_key = $gsValues['GEOCODING_API_KEY'] ?? '98014f166281ee9497b1ce808e5bc2a6';

		if(@$_GET['cmd'] == 'latlng')
		{
		        $lat = $_GET["lat"];
			$lng = $_GET["lng"];

		        $url = $geo_api_url.'/reverse?key='.$geo_api_key.'&lat='.$lat.'&lon='.$lng.'&format=json';
				$data = @file_get_contents($url);
				$jsondata = json_decode($data,true);

				// Use Nominatim's pre-formatted display_name
				$result = $jsondata['display_name'] ?? null;

				echo json_encode($result);
				die;
		}

		if(@$_GET['cmd'] == 'address')
		{
				$result = array();

				$search = urlencode($_GET["search"]);

		        $url = $geo_api_url.'/search?key='.$geo_api_key.'&q='.$search;
				$data = @file_get_contents($url);
				$jsondata = json_decode($data,true);

				if(is_array($jsondata))
				{
					for ($i=0; $i<count($jsondata); $i++)
					{
						// Use Nominatim's pre-formatted display_name
						$address = $jsondata[$i]['display_name'] ?? '';

						$lat = $jsondata[$i]['lat'];
						$lng = $jsondata[$i]['lon'];

						$result[] = array('address' => $address, 'lat' => $lat, 'lng' => $lng);
					}
				}

				echo json_encode($result);
				die;
		}
?>
