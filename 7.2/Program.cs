using System.Resources;
using System.Text.RegularExpressions;
using Microsoft.VisualBasic;
using Microsoft.Z3;

public record Vector {
    public int X;
    public int Y;

    public Vector Add(Vector v){
        return new Vector{
            X = X + v.X,
            Y = Y + v.Y
        };
    }

    public Vector Sub(Vector v){
        return new Vector{
            X = X - v.X,
            Y = Y - v.Y
        };
    }

    public Vector Scale(int scalar){
        return new Vector{
            X = X * scalar,
            Y = Y * scalar
        };
    }

    public Vector Midpoint(Vector v){
        return new Vector{
            X = (X + v.X) / 2,
            Y = (Y + v.Y) / 2
        };
    }

    public override string ToString(){
        return $"({X},{Y})";
    }
}

public enum PositionType {
    absolute,
    relative,
    midpoint,
}

public enum RelationType {
    relative,
    midpoint,
}

public record Relation {
    public required RelationType Type;
    public required Node To;
    public required Node From;
    public Vector? Relative;
    public Node? NodeCenter;
}

public class Node {
    public required string Id { get ; set; }
    public Vector? Position { get; set; }
    public required List<Relation> Relations { get; set; }
}

public partial class Program { 
    public static Vector? GetPosition(int depth, Node node, HashSet<Node> seen){
        Console.WriteLine($"[{depth}] Getting node {node.Id} position");

        if(seen.Contains(node)){
            Console.WriteLine($"[{depth}] Node {node.Id} already seen in search stack: {string.Join(",", seen.ToList().Select(s => s.Id))}");
            return null;
        };
        
        if(node.Position != null){
            Console.WriteLine($"[{depth}] Position already computed for {node.Id} {node.Position}");
            return node.Position;
        }

        seen.Add(node);
        foreach(var relation in node.Relations){
            if(node.Position != null){
                Console.WriteLine($"[{depth}] Found position for {node.Id} {node.Position}");
                return node.Position;
            }

            switch(relation.Type){
                case RelationType.relative:
                    Console.WriteLine($"[{depth}] Relation {relation.Type} {relation.To.Id} {relation.From.Id}");
                    if(node == relation.To){
                        node.Position = GetPosition(depth + 1, relation.From, seen)?.Add(relation.Relative!);
                    }
                    else{
                        node.Position = GetPosition(depth + 1, relation.To, seen)?.Sub(relation.Relative!);
                    }
                break;

                case RelationType.midpoint:
                    Console.WriteLine($"[{depth}] Relation {relation.Type} {relation.To.Id} {relation.NodeCenter?.Id} {relation.From.Id}");
                    if(node == relation.To){
                        var opposed = GetPosition(depth + 1, relation.From, seen);
                        if(opposed != null)
                            node.Position = GetPosition(depth + 1, relation.NodeCenter!, seen)?.Scale(2)?.Sub(opposed);
                    }
                    else if(node == relation.From){
                        var opposed = GetPosition(depth + 1, relation.To, seen);
                        if(opposed != null)
                            node.Position = GetPosition(depth + 1, relation.NodeCenter!, seen)?.Scale(2)?.Sub(opposed);
                    }
                    else{
                        var opposed = GetPosition(depth + 1, relation.To, seen);
                        if(opposed != null)
                            node.Position = GetPosition(depth + 1, relation.To, seen)?.Midpoint(opposed);
                    }
                break;
            }
        }

        // if(node.Position == null){
        //     throw new Exception($"Node {node.Id} could not be computed");
        // }

        seen.Remove(node);

        Console.WriteLine($"[{depth}] Got null position for {node.Id} {node.Position}");
        return node.Position;
    }

    public static Node UpsertNode(string id, Dictionary<string, Node> nodes){
        Node node;
        var e = nodes.TryGetValue(id, out node!);
        if (!e){
            node = new(){
                Id = id,
                Relations = []
            };
            nodes[id] = node;
        }

        return node;
    }

    public static (ArithExpr x, ArithExpr y) UpsertPoint(Context z, string id, Dictionary<string, (ArithExpr x, ArithExpr y)> points){
        (ArithExpr x, ArithExpr y) point;
        var e = points.TryGetValue(id, out point!);
        if (!e){
            point = (z.MkRealConst(id + "x"), z.MkRealConst(id + "y"));
            points[id] = point;
        }

        return point;
    }

    public static async Task Main(){
        Dictionary<PositionType, Regex> regexes = new(){
            [PositionType.absolute] = new Regex("^(?<id>\\w+) is at (?<x>[-+\\d]+),(?<y>[-+\\d]+)$"),
            [PositionType.relative] = new Regex("^(?<id>\\w+) is (?<x>[-+\\d]+),(?<y>[-+\\d]+) from (?<rel>\\w+)$"),
            [PositionType.midpoint] = new Regex("^(?<id>\\w+) is between (?<ref1>\\w+) and (?<ref2>\\w+)$"),
        };

        Dictionary<string, Node> nodes = [];
        Dictionary<string, (ArithExpr x, ArithExpr y)> points = [];
        using var z = new Context();
        var s = z.MkSolver();

        await foreach (var line in File.ReadLinesAsync("input.txt")){
            var processed = false;
            foreach(var (type, reg) in regexes){
                var m = reg.Match(line);
                if(!m.Success) continue;

                var id = m.Groups["id"]?.Value ?? throw new Exception("No id matched by regex");
                var x = m.Groups["x"]?.Value;
                var y = m.Groups["y"]?.Value;
                var rel = m.Groups["rel"]?.Value;
                var ref1 = m.Groups["ref1"]?.Value;
                var ref2 = m.Groups["ref2"]?.Value;
                
                // Console.WriteLine($"Location '{line}': {type}, {id}, {x}, {y}, {rel}, {ref1}, {ref2}");
                
                var p = UpsertPoint(z, id, points);
                
                switch(type){
                    case PositionType.absolute:
                        s.Assert(z.MkEq(p.x, z.MkReal(int.Parse(x!))));
                        s.Assert(z.MkEq(p.y, z.MkReal(int.Parse(y!))));
                    break;

                    case PositionType.relative:
                        var relPoint = UpsertPoint(z, rel!, points);
                        s.Assert(z.MkEq(
                            p.x, 
                            z.MkAdd(z.MkReal(int.Parse(x!)), relPoint.x)
                        ));

                        s.Assert(z.MkEq(
                            p.y, 
                            z.MkAdd(z.MkReal(int.Parse(y!)), relPoint.y)
                        ));

                    break;

                    case PositionType.midpoint:
                        var ref1Point = UpsertPoint(z, ref1!, points);
                        var ref2Point = UpsertPoint(z, ref2!, points);

                        s.Assert(z.MkEq(
                            p.x,
                            z.MkDiv(z.MkAdd(ref1Point.x, ref2Point.x), z.MkReal(2))
                        ));

                        s.Assert(z.MkEq(
                            p.y,
                            z.MkDiv(z.MkAdd(ref1Point.y, ref2Point.y), z.MkReal(2))
                        ));
                    break;
                }

                processed = true;
            }

            if(!processed){
                throw new Exception($"Line '{line}' not matched any regexes");
            }
        }

        if(s.Check() == Status.SATISFIABLE){
            var (x, y) = points["X"]!;
            Console.WriteLine($"{s.Model.Evaluate(x)},{s.Model.Evaluate(y)}");
        }
        else{
            Console.WriteLine("unsolvable!");
        }
    }
}
